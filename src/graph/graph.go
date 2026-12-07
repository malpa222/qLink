package graph

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	d "open-adr/src/decision"
	m "open-adr/src/markdown"
)

const Directory = "docs/adr"

type Graph struct {
	reader *m.Reader
}

func New(reader *m.Reader) *Graph {
	return &Graph{reader: reader}
}

func (g *Graph) Resolve(reference string) (d.Decision, error) {
	name, ok := strings.CutPrefix(reference, Directory+"/")
	if !ok || !fs.ValidPath(name) || !strings.HasSuffix(name, ".md") || strings.ContainsRune(name, 0) {
		return d.Decision{}, errors.New("expected a repo-relative .md path under " + Directory + "/")
	}

	content, err := g.reader.ReadFile(name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = errors.New("decision not found")
		}

		return d.Decision{}, fmt.Errorf("get decision %q: %w", reference, err)
	}

	return d.Decision{
		Path:     reference,
		Markdown: content,
	}, nil
}
