package add_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/read"
)

func TestRegisterWritesMarkdownNote(t *testing.T) {
	t.Chdir(t.TempDir())
	want := add.Input{
		Title: "Use Markdown", Status: "accepted", Context: "Review changes.",
		Decision: "Write decisions in Markdown.", Consequences: "Readable diffs.",
	}
	got, err := add.Add(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "use-markdown" {
		t.Fatalf("unexpected name %q", got.Name)
	}
	note, err := os.ReadFile(filepath.Join("docs", "adr", "ADR", got.Name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	frontmatter, body, ok := strings.Cut(string(note), "\n---\n")
	if !ok {
		t.Fatal("missing frontmatter delimiter")
	}
	if !slices.Contains(strings.Split(frontmatter, "\n"), "status: "+want.Status) {
		t.Errorf("expected status %q in frontmatter: %s", want.Status, frontmatter)
	}
	wantBody := want.Title +
		"\n\n## context\n\n" + want.Context + "\n\n## decision\n\n" + want.Decision +
		"\n\n## consequences\n\n" + want.Consequences
	if strings.TrimSpace(body) != wantBody {
		t.Errorf("Markdown body: got %q, want %q", body, wantBody)
	}
}

func TestRegisterRequiresStatusAndConsequences(t *testing.T) {
	t.Chdir(t.TempDir())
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
	t.Chdir(t.TempDir())
	want := add.Input{
		Title: "Use Markdown", Status: "accepted", Context: "Review changes.",
		Decision: "Write decisions in Markdown.", Consequences: "Readable diffs.",
	}
	got, err := add.Add(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "use-markdown" {
		t.Fatalf("unexpected name %q", got.Name)
	}

	res, err := graph.Execute("MATCH (a:ADR) RETURN a.name, a.title, a.status, a.context, a.decision, a.consequences", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || !slices.Equal(res.Rows[0], []any{got.Name, want.Title, want.Status, want.Context, want.Decision, want.Consequences}) {
		t.Fatalf("reopened store: got %v, want one ADR matching %+v", res.Rows, want)
	}
}

func TestRegisterRelatedADRs(t *testing.T) {
	t.Chdir(t.TempDir())
	first, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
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

	edges, err := graph.Execute(`MATCH (a:ADR)-[:RELATED_TO]->(b:ADR)
		RETURN a.name, b.name ORDER BY b.name`, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]any{{source.Name, second.Name}, {source.Name, first.Name}}
	if !reflect.DeepEqual(edges.Rows, want) {
		t.Errorf("RELATED_TO edges: got %v, want %v", edges.Rows, want)
	}
	missing, err := graph.Execute(`MATCH (a:ADR {name: 'missing'}) RETURN a.name`, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing.Rows) != 0 {
		t.Error("registering a missing reference created an ADR")
	}
}

func TestRegisterRejectsDuplicateName(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	first, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
	before, err := read.Read(read.Input{Name: first.Name})
	if err != nil || before.Record == nil {
		t.Fatalf("read original: %+v, %v", before, err)
	}
	duplicate := add.Input{Title: "  USE MARKDOWN  ", Status: "rejected", Context: "Different context", Decision: "Different decision", Consequences: "Keep the old format."}
	if _, err := add.Add(duplicate); err == nil {
		t.Fatal("registering the same ADR name twice succeeded")
	}
	got, err := read.Read(read.Input{Name: first.Name})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Record, before.Record) {
		t.Errorf("duplicate changed original: got %+v, want %+v", got.Record, before.Record)
	}
}
