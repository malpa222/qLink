package tests

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/malpa222/open-adr/internal/add"
	"github.com/malpa222/open-adr/internal/read"

	relate "github.com/relatedb/relate/clients/go"
)

func TestRegisterWritesMarkdownNote(t *testing.T) {
	dir, want := registerTestADR(t)
	note, err := os.ReadFile(filepath.Join(dir, "ADR", want.Name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(note), "\n---\n")
	wantBody := want.Title + "\n\n## context\n\n" + want.Context + "\n\n## decision\n\n" + want.Decision
	if !ok || strings.TrimSpace(body) != wantBody {
		t.Errorf("Markdown body: got %q, want %q", body, wantBody)
	}
}

func TestRegisterPersistsQueryableADR(t *testing.T) {
	dir, want := registerTestADR(t)

	conn := openTestReader(t, dir)
	res, err := conn.Query("MATCH (a:ADR) RETURN a.name, a.title, a.context, a.decision")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || !slices.Equal(res.Rows[0], []any{want.Name, want.Title, want.Context, want.Decision}) {
		t.Fatalf("reopened store: got %v, want one ADR matching %+v", res.Rows, want)
	}
}

func TestRegisterRelatedADRs(t *testing.T) {
	dir, first := registerTestADR(t)
	second, err := add.Add(add.Input{Title: "Use Git"})
	if err != nil {
		t.Fatal(err)
	}
	source, err := add.Add(add.Input{
		Title:   "Publish decisions",
		Related: []string{first.Name, "missing", second.Name, first.Name},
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
	_, first := registerTestADR(t)
	duplicate := add.Input{Title: "  USE MARKDOWN  ", Context: "Different context", Decision: "Different decision"}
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
