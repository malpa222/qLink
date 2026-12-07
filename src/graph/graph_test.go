package graph_test

import (
	"os"
	"path/filepath"
	"testing"

	d "open-adr/src/decision"
	g "open-adr/src/graph"
	m "open-adr/src/markdown"
)

func openGraph(t *testing.T) (*g.Graph, string) {
	t.Helper()

	repo := t.TempDir()
	dir := filepath.Join(repo, g.Directory)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	reader, err := m.Open(repo, g.Directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close() })

	return g.New(reader), dir
}

func TestResolveRejectsInvalidReferences(t *testing.T) {
	graph, _ := openGraph(t)

	for _, reference := range []string{
		"",
		"queue.md",
		"/docs/adr/queue.md",
		"docs/adr-other/queue.md",
		"docs/adr/../queue.md",
		"docs/adr//queue.md",
		"docs/adr/./queue.md",
		"docs/adr/queue\x00.md",
		"docs/adr/queue.txt",
	} {
		t.Run(reference, func(t *testing.T) {
			_, err := graph.Resolve(reference)

			if err == nil || err.Error() != "expected a repo-relative .md path under docs/adr/" {
				t.Fatalf("Resolve(%q) error = %v, want invalid reference", reference, err)
			}
		})
	}
}

func TestResolveAcceptsLinuxFilenameCharacters(t *testing.T) {
	graph, dir := openGraph(t)

	for _, name := range []string{`..\queue.md`, "file:stream.md"} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("# Decision\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			reference := g.Directory + "/" + name
			got, err := graph.Resolve(reference)

			want := d.Decision{Path: reference, Markdown: "# Decision\n"}
			if err != nil || got != want {
				t.Fatalf("Resolve(%q) = %+v, %v; want %+v", reference, got, err, want)
			}
		})
	}
}
