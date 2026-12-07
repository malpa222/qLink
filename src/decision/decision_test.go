package decision

import (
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
		"docs/adr/queue\x00.md",
		"docs/adr/queue.txt",
	} {
		t.Run(reference, func(t *testing.T) {
			_, err := GetDecision(nil, reference)
			if err == nil || err.Error() != "expected a repo-relative .md path under docs/adr/" {
				t.Fatalf("GetDecision(%q) error = %v, want invalid reference", reference, err)
			}
		})
	}
}

type readDecisionFunc func(string) (string, error)

func (read readDecisionFunc) ReadDecision(name string) (string, error) {
	return read(name)
}

func TestGetDecisionAcceptsLinuxFilenameCharacters(t *testing.T) {
	for _, name := range []string{`..\queue.md`, "file:stream.md"} {
		t.Run(name, func(t *testing.T) {
			reader := readDecisionFunc(func(got string) (string, error) {
				if got != name {
					t.Fatalf("ReadDecision path = %q, want %q", got, name)
				}
				return "# Decision", nil
			})

			reference := Directory + "/" + name
			record, err := GetDecision(reader, reference)

			if err != nil || record.Path != reference || record.Markdown != "# Decision" {
				t.Fatalf("GetDecision(%q) = %+v, %v", reference, record, err)
			}
		})
	}
}
