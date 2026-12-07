package decision

import (
	"errors"
	"testing"
)

func TestGetDecisionRejectsInvalidReferences(t *testing.T) {
	for _, reference := range []string{
		"",
		"queue.md",
		"/docs/adr/queue.md",
		"docs/adr-other/queue.md",
		"docs/adr/../queue.md",
		"docs/adr//queue.md",
		"docs/adr/./queue.md",
		"docs/adr/..\\queue.md",
		"docs/adr/file:stream.md",
		"docs/adr/queue.txt",
	} {
		t.Run(reference, func(t *testing.T) {
			_, err := GetDecision(nil, reference)
			if !errors.Is(err, ErrInvalidReference) {
				t.Fatalf("GetDecision(%q) error = %v, want invalid reference", reference, err)
			}
		})
	}
}
