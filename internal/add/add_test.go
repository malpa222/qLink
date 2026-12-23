package add_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/read"
	"github.com/malpa222/qlink/internal/testutil"

	relate "github.com/relatedb/relate/clients/go"
)

func TestRegisterWritesMarkdownNote(t *testing.T) {
	dir, want := testutil.RegisterADR(t)
	note, err := os.ReadFile(filepath.Join(dir, "ADR", want.Name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	frontmatter, body, ok := strings.Cut(string(note), "\n---\n")
	if !ok {
		t.Fatal("missing frontmatter delimiter")
	}
	if !slices.Contains(strings.Split(frontmatter, "\n"), "status: "+want.Content.Status) {
		t.Errorf("expected status %q in frontmatter: %s", want.Content.Status, frontmatter)
	}
	wantBody := want.Content.Title +
		"\n\n## context\n\n" + want.Content.Context + "\n\n## decision\n\n" + want.Content.Decision +
		"\n\n## consequences\n\n" + want.Content.Consequences
	if strings.TrimSpace(body) != wantBody {
		t.Errorf("Markdown body: got %q, want %q", body, wantBody)
	}
}

func TestRegisterRequiresStatusAndConsequences(t *testing.T) {
	testutil.RegisterADR(t)
	for _, tc := range []struct {
		status       string
		consequences string
	}{
		{"", "Track history"},
		{"Accepted", "Track history"},
		{"cancelled", "Track history"},
		{"proposed", ""},
		{"rejected", " \t\n"},
	} {
		in := add.Input{Title: "Use Git", Status: tc.status, Context: "Track changes", Decision: "Commit ADRs", Consequences: tc.consequences}
		if _, err := add.Add(in); err == nil {
			t.Fatalf("accepted status %q and consequences %q", tc.status, tc.consequences)
		}
	}
	got, err := read.Read(read.Input{Name: "use-git"})
	if err != nil || got.Record != nil {
		t.Fatalf("read after rejected adds: %+v, %v", got, err)
	}
}

func TestRegisterPersistsQueryableADR(t *testing.T) {
	dir, want := testutil.RegisterADR(t)

	conn := openTestReader(t, dir)
	res, err := conn.Query("MATCH (a:ADR) RETURN a.name, a.title, a.status, a.context, a.decision, a.consequences")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || !slices.Equal(res.Rows[0], []any{want.Name, want.Content.Title, want.Content.Status, want.Content.Context, want.Content.Decision, want.Content.Consequences}) {
		t.Fatalf("reopened store: got %v, want one ADR matching %+v", res.Rows, want)
	}
}

func TestRegisterRelatedADRs(t *testing.T) {
	dir, first := testutil.RegisterADR(t)
	second, err := add.Add(add.Input{Title: "Use Git", Status: "accepted", Consequences: "Retain history."})
	if err != nil {
		t.Fatal(err)
	}
	source, err := add.Add(add.Input{
		Title:        "Publish decisions",
		Status:       "proposed",
		Consequences: "Readers need repository access.",
		Related:      []string{first.Name, "missing", second.Name, first.Name},
	})
	if err != nil {
		t.Fatal(err)
	}

	conn := openTestReader(t, dir)
	edges, err := conn.Query(`MATCH (a:ADR)-[:RELATED_TO]->(b:ADR)
		RETURN a.name, b.name ORDER BY b.name`)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]any{{source.Name, second.Name}, {source.Name, first.Name}}
	if !reflect.DeepEqual(edges.Rows, want) {
		t.Errorf("RELATED_TO edges: got %v, want %v", edges.Rows, want)
	}
	missing, err := conn.Query(`MATCH (a:ADR {name: 'missing'}) RETURN a.name`)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing.Rows) != 0 {
		t.Error("registering a missing reference created an ADR")
	}
}

func TestRegisterRejectsDuplicateName(t *testing.T) {
	_, first := testutil.RegisterADR(t)
	duplicate := add.Input{Title: "  USE MARKDOWN  ", Status: "rejected", Context: "Different context", Decision: "Different decision", Consequences: "Keep the old format."}
	if _, err := add.Add(duplicate); err == nil {
		t.Fatal("registering the same ADR name twice succeeded")
	}
	got, err := read.Read(read.Input{Name: first.Name})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Record, &first) {
		t.Errorf("duplicate changed original: got %+v, want %+v", got.Record, first)
	}
}

func openTestReader(t *testing.T, dir string) *relate.Connection {
	t.Helper()
	db, err := relate.OpenReadOnly(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	conn, err := db.Connect()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}
