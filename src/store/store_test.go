package store_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"open-adr/src/store"
)

func openStore(t *testing.T) (*store.Store, string) {
	t.Helper()

	repo := t.TempDir()
	dir := filepath.Join(repo, "adr")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	store, err := store.Open(repo, "adr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store, dir
}

func TestCreateFilePublishesOneCompleteDecision(t *testing.T) {
	store, dir := openStore(t)
	parent := filepath.Join(dir, "queue")
	if err := os.Mkdir(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join("queue", "decision.md")

	type result struct {
		content string
		err     error
	}
	const writers = 8
	body := strings.Repeat("Queue entries retain their original order.\r\n", 4096)
	start := make(chan struct{})
	results := make(chan result, writers)
	for i := range writers {
		go func() {
			content := fmt.Sprintf("# Option %d\r\n\r\n%s", i, body)
			<-start
			results <- result{content, store.CreateFile(name, content)}
		}()
	}
	close(start)

	var first string
	var firstErr error
	for {
		first, firstErr = store.ReadFile(name)
		if !errors.Is(firstErr, fs.ErrNotExist) || len(results) == writers {
			break
		}
	}

	var want string
	var winners int
	for range writers {
		result := <-results
		switch {
		case result.err == nil:
			winners++
			want = result.content
		case !errors.Is(result.err, fs.ErrExist):
			t.Errorf("losing writer error = %v, want file already exists", result.err)
		}
	}
	if winners != 1 {
		t.Fatalf("successful writers = %d, want 1", winners)
	}
	if firstErr == nil && first != want {
		t.Errorf("first visible decision did not match the winner: read %d bytes, want %d", len(first), len(want))
	} else if firstErr != nil && !errors.Is(firstErr, fs.ErrNotExist) {
		t.Errorf("reading decision during publication: %v", firstErr)
	}
	if got, err := store.ReadFile(name); err != nil || got != want {
		t.Errorf("published decision did not match the winner: read %d bytes, want %d (error: %v)", len(got), len(want), err)
	}
	assertOnlyEntry(t, parent, "decision.md")
}

func TestCreateFileRejectsParentSymlinkOutsideStore(t *testing.T) {
	store, dir := openStore(t)
	outside := filepath.Join(dir, "..", "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "outside"), filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	name := filepath.Join("link", "decision.md")
	if err := store.CreateFile(name, "# Decision\n"); err == nil {
		t.Errorf("CreateFile(%q) followed a parent symlink outside the store", name)
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Errorf("outside directory entries = %v, %v; want an empty directory", entries, err)
	}
	assertOnlyEntry(t, dir, "link")
}

func TestCreateFileCleansUpAfterPublicationFailure(t *testing.T) {
	store, dir := openStore(t)
	const name = "decision.md"
	const original = "# Original\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := store.CreateFile(name, "# Replacement\n"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("CreateFile(%q) = %v, want file already exists", name, err)
	}
	if got, err := store.ReadFile(name); err != nil || got != original {
		t.Errorf("original decision = %q, %v; want %q", got, err, original)
	}
	assertOnlyEntry(t, dir, name)
}

func TestCreateFileDoesNotCreateMissingParent(t *testing.T) {
	store, dir := openStore(t)
	name := filepath.Join("missing", "decision.md")
	if err := store.CreateFile(name, "# Decision\n"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("CreateFile(%q) = %v, want missing parent error", name, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("parent stat error = %v, want parent to remain absent", err)
	}
}

func assertOnlyEntry(t *testing.T, dir, name string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != name {
		t.Errorf("directory entries = %v, %v; want only %q", entries, err, name)
	}
}
