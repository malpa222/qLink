package decision

import (
	"testing"
)

func TestResolveReferenceRejectsInvalidReferences(t *testing.T) {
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
			_, err := ResolveReference(reference)

			if err == nil || err.Error() != "expected a repo-relative .md path under docs/adr/" {
				t.Fatalf("ResolveReference(%q) error = %v, want invalid reference", reference, err)
			}
		})
	}
}

func TestResolveReferenceAcceptsLinuxFilenameCharacters(t *testing.T) {
	for _, name := range []string{`..\queue.md`, "file:stream.md"} {
		t.Run(name, func(t *testing.T) {
			reference := Directory + "/" + name
			resolved, err := ResolveReference(reference)

			if err != nil || resolved != name {
				t.Fatalf("ResolveReference(%q) = %q, %v, want %q", reference, resolved, err, name)
			}
		})
	}
}
