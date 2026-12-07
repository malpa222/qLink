package graph_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/malpa222/open-adr/internal/graph"
)

func TestInitLeavesExistingDirectoryUntouched(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("docs", "adr")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("initialization wrote to an existing directory: %v", entries)
	}
}
