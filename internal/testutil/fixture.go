package testutil

import (
	"path/filepath"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/record"
)

func RegisterADR(t *testing.T) (string, record.Record) {
	t.Helper()
	t.Chdir(t.TempDir())
	dir := filepath.Join("docs", "adr")
	t.Setenv("RELATE_SNAPSHOT_FORMAT", "")
	t.Setenv("RELATE_MARKDOWN_BODY_PROPERTIES", "")
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	want := record.New(record.Content{
		Title:        "Use Markdown",
		Status:       record.Accepted,
		Context:      "ADRs need readable diffs.",
		Decision:     "Keep decisions in Markdown.",
		Consequences: "Reviews need no special tooling.",
		Scopes:       []string{},
		Tags:         []string{"docs", "plain text"},
	})
	got, err := add.Add(add.Input{
		Title:        want.Content.Title,
		Status:       want.Content.Status,
		Context:      want.Content.Context,
		Decision:     want.Content.Decision,
		Consequences: want.Content.Consequences,
		Tags:         want.Content.Tags,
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
