package decision

import (
	"errors"
	"fmt"
	"strings"
)

const Directory = "docs/adr"

// Reader reads a Markdown record by its path relative to the ADR directory.
type Reader interface {
	ReadDecision(name string) (string, error)
}

type Record struct {
	Path     string
	Markdown string
}

func GetDecision(reader Reader, reference string) (Record, error) {
	name, ok := strings.CutPrefix(reference, Directory+"/")

	if !ok {
		return Record{}, errors.New("expected a repo-relative .md path under " + Directory + "/")
	}

	markdown, err := reader.ReadDecision(name)
	if err != nil {
		return Record{}, fmt.Errorf("get decision %q: %w", reference, err)
	}

	return Record{
		Path:     reference,
		Markdown: markdown,
	}, nil
}
