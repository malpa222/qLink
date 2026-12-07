package graph_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	d "open-adr/src/decision"
	g "open-adr/src/graph"
	"open-adr/src/store"
)

func openGraph(t *testing.T) (*g.Graph, string) {
	t.Helper()

	repo := t.TempDir()
	dir := filepath.Join(repo, d.Directory)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	store, err := store.Open(repo, d.Directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	return g.New(store), dir
}

func TestGraphRejectsInvalidReferences(t *testing.T) {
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

			err = graph.Add(reference, "# Decision\n")
			if err == nil || !strings.Contains(err.Error(), "expected a repo-relative .md path under docs/adr/") {
				t.Fatalf("Add(%q) error = %v, want invalid reference", reference, err)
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

			reference := d.Directory + "/" + name
			got, err := graph.Resolve(reference)

			want := d.Decision{Path: reference, Markdown: "# Decision\n"}
			if err != nil || got != want {
				t.Fatalf("Resolve(%q) = %+v, %v; want %+v", reference, got, err, want)
			}
		})
	}
}

func TestAddRejectsBlankMarkdown(t *testing.T) {
	graph, dir := openGraph(t)

	for _, markdown := range []string{"", "\t \r\n\u00a0"} {
		err := graph.Add(d.Directory+"/queue.md", markdown)
		if err == nil || !strings.Contains(err.Error(), "markdown must not be blank") {
			t.Fatalf("Add with markdown %q error = %v, want blank markdown error", markdown, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "queue.md")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("stat after rejected Add with markdown %q error = %v, want no file", markdown, err)
		}
	}
}

func TestAddRoundTripsMarkdownAndLinuxFilenames(t *testing.T) {
	graph, _ := openGraph(t)

	for _, name := range []string{"queue.md", `..\queue.md`, "file:stream.md"} {
		t.Run(name, func(t *testing.T) {
			record := d.Decision{
				Path:     d.Directory + "/" + name,
				Markdown: "  # Decision\r\n\r\nUse a queue.  \r\n\t",
			}
			if err := graph.Add(record.Path, record.Markdown); err != nil {
				t.Fatalf("Add(%q): %v", record.Path, err)
			}
			got, err := graph.Resolve(record.Path)
			if err != nil || got != record {
				t.Fatalf("Resolve(%q) = %+v, %v; want %+v", record.Path, got, err, record)
			}
		})
	}
}

func TestAddDoesNotOverwriteExistingDecision(t *testing.T) {
	graph, dir := openGraph(t)
	original := d.Decision{Path: d.Directory + "/queue.md", Markdown: "# Original\n"}
	if err := os.WriteFile(filepath.Join(dir, "queue.md"), []byte(original.Markdown), 0o644); err != nil {
		t.Fatal(err)
	}

	err := graph.Add(original.Path, "# Replacement\n")
	if !errors.Is(err, fs.ErrExist) || !strings.Contains(err.Error(), "decision already exists") {
		t.Fatalf("Add(%q) error = %v, want decision already exists", original.Path, err)
	}
	got, err := graph.Resolve(original.Path)
	if err != nil || got != original {
		t.Fatalf("Resolve(%q) after duplicate Add = %+v, %v; want %+v", original.Path, got, err, original)
	}
}

func TestAddDoesNotCreateMissingParent(t *testing.T) {
	graph, _ := openGraph(t)
	record := d.Decision{Path: d.Directory + "/missing/queue.md", Markdown: "# Decision\n"}

	err := graph.Add(record.Path, record.Markdown)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), record.Path) {
		t.Fatalf("Add(%q) error = %v, want missing parent error with decision path", record.Path, err)
	}
}
