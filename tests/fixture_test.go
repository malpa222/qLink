package tests

import (
	"path/filepath"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/record"
)

func registerTestADR(t *testing.T) (string, record.Record) {
	t.Helper()
	t.Chdir(t.TempDir())
	dir := filepath.Join("docs", "adr")
	t.Setenv("RELATE_SNAPSHOT_FORMAT", "")
	t.Setenv("RELATE_MARKDOWN_BODY_PROPERTIES", "")
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	want := record.NewRecord("Use Markdown", record.Accepted, "ADRs need readable diffs.", "Keep decisions in Markdown.", "Reviews need no special tooling.", []string{"docs", "plain text"})
	got, err := add.Add(add.Input{
		Title:        want.Title,
		Status:       want.Status,
		Context:      want.Context,
		Decision:     want.Decision,
		Consequences: want.Consequences,
		Tags:         want.Tags,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != want.Name {
		t.Fatalf("got %q, want %q", got.Name, want.Name)
	}
	res, err := graph.Execute("MATCH (a:ADR) RETURN a.created_at, a.modified_at", nil)
	if err != nil {
		t.Fatal(err)
	}
	want.CreatedAt = res.Rows[0][0].(int64)
	want.ModifiedAt = res.Rows[0][1].(int64)
	return dir, want
}
