package mcpserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	g "open-adr/src/graph"
	m "open-adr/src/markdown"
)

func TestGetDecision(t *testing.T) {
	repo := t.TempDir()
	const reference = "docs/adr/queue/choose.md"
	filename := filepath.Join(repo, filepath.FromSlash(reference))

	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		t.Fatal(err)
	}

	write := func(name, text string) {
		t.Helper()

		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(filename, "# Use a queue\n")

	reader, err := m.Open(repo, "docs/adr")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	server, err := New(g.New(reader)).Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil)
	session, err := client.Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	call := func(path string) *mcp.CallToolResult {
		t.Helper()

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name:      "get_decision",
			Arguments: map[string]any{"path": path},
		})
		if err != nil {
			t.Fatal(err)
		}

		return result
	}

	checkRecord := func(path, text string) {
		t.Helper()

		result := call(path)

		record, ok := result.StructuredContent.(map[string]any)
		if result.IsError || !ok ||
			record["path"] != path ||
			record["markdown"] != text {
			t.Fatalf("get_decision(%q) = %+v, want Markdown %q and its citation path", path, result, text)
		}
	}

	checkRecord(reference, "# Use a queue\n")

	write(filename, "# Use FIFO\n")
	checkRecord(reference, "# Use FIFO\n")

	const renamed = "docs/adr/queue/fifo.md"
	if err := os.Rename(filename, filepath.Join(repo, filepath.FromSlash(renamed))); err != nil {
		t.Fatal(err)
	}

	result := call(reference)
	if !result.IsError || len(result.Content) != 1 {
		t.Fatalf("get_decision(%q) = %+v, want a not-found tool error", reference, result)
	}

	if text, ok := result.Content[0].(*mcp.TextContent); !ok ||
		!strings.Contains(text.Text, "decision not found") {
		t.Fatalf("get_decision(%q) content = %+v, want decision not found", reference, result.Content[0])
	}

	checkRecord(renamed, "# Use FIFO\n")

	t.Run("symlink outside ADR directory", func(t *testing.T) {
		outside := filepath.Join(repo, "outside.md")
		write(outside, "# Not an ADR\n")

		if err := os.Symlink(outside, filename); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}

		if result := call(reference); !result.IsError || result.StructuredContent != nil {
			t.Fatalf("get_decision followed a symlink outside docs/adr/: %+v", result)
		}
	})
}
