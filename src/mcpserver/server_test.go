package mcpserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	g "open-adr/src/graph"
	"open-adr/src/store"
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

	session := connectTestSession(t, repo)

	checkDecision(t, session, reference, "# Use a queue\n")

	write(filename, "# Use FIFO\n")
	checkDecision(t, session, reference, "# Use FIFO\n")

	const renamed = "docs/adr/queue/fifo.md"
	if err := os.Rename(filename, filepath.Join(repo, filepath.FromSlash(renamed))); err != nil {
		t.Fatal(err)
	}

	result := callTool(t, session, "get_decision", map[string]any{"path": reference})
	if !result.IsError || len(result.Content) != 1 {
		t.Fatalf("get_decision(%q) = %+v, want a not-found tool error", reference, result)
	}

	if text, ok := result.Content[0].(*mcp.TextContent); !ok ||
		!strings.Contains(text.Text, "decision not found") {
		t.Fatalf("get_decision(%q) content = %+v, want decision not found", reference, result.Content[0])
	}

	checkDecision(t, session, renamed, "# Use FIFO\n")

	t.Run("symlink outside ADR directory", func(t *testing.T) {
		outside := filepath.Join(repo, "outside.md")
		write(outside, "# Not an ADR\n")

		if err := os.Symlink(outside, filename); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}

		if result := callTool(t, session, "get_decision", map[string]any{"path": reference}); !result.IsError || result.StructuredContent != nil {
			t.Fatalf("get_decision followed a symlink outside docs/adr/: %+v", result)
		}
	})
}

func TestAddDecision(t *testing.T) {
	repo := t.TempDir()
	const path = "docs/adr/queue/fifo.md"
	filename := filepath.Join(repo, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		t.Fatal(err)
	}
	session := connectTestSession(t, repo)

	const markdown = "# Use FIFO\r\n\r\n## Context\r\nJobs arrive in order.\r\n\r\n" +
		"## Related\r\n- [Choose a queue](choose.md)\r\n\r\n" +
		"## Decision\r\nProcess jobs in arrival order.\r\n\r\n## Consequences\r\nLater jobs wait.  "
	result := callTool(t, session, "add_decision", map[string]any{
		"path":     path,
		"markdown": markdown,
	})
	record, ok := result.StructuredContent.(map[string]any)
	if result.IsError || !ok || len(record) != 1 || record["path"] != path {
		t.Fatalf("add_decision(%q) = %+v, want only the citation path", path, result)
	}
	checkDecision(t, session, path, markdown)

	result = callTool(t, session, "add_decision", map[string]any{
		"path":     path,
		"markdown": "# Use LIFO\n",
	})
	if !result.IsError || result.StructuredContent != nil {
		t.Fatalf("add_decision(%q) conflict = %+v, want a tool error", path, result)
	}
	checkDecision(t, session, path, markdown)

	saved, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != markdown {
		t.Fatalf("ADR file content = %q, want %q", saved, markdown)
	}
}

func connectTestSession(t *testing.T, repo string) *mcp.ClientSession {
	t.Helper()

	store, err := store.Open(repo, "docs/adr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	server, err := New(g.New(store)).Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil)
	session, err := client.Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func checkDecision(t *testing.T, session *mcp.ClientSession, path, markdown string) {
	t.Helper()

	result := callTool(t, session, "get_decision", map[string]any{"path": path})
	record, ok := result.StructuredContent.(map[string]any)
	if result.IsError || !ok || record["path"] != path || record["markdown"] != markdown {
		t.Fatalf("get_decision(%q) = %+v, want Markdown %q and its citation path", path, result, markdown)
	}
}
