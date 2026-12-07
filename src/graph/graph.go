package graph

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	d "open-adr/src/decision"
	"open-adr/src/store"
)

type Graph struct {
	store *store.Store
}

func New(store *store.Store) *Graph {
	return &Graph{store: store}
}

func (g *Graph) Resolve(reference string) (d.Decision, error) {
	record, err := d.New(reference)
	if err != nil {
		return d.Decision{}, err
	}

	content, err := g.store.ReadFile(record.ADRRelativePath())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = errors.New("decision not found")
		}

		return d.Decision{}, fmt.Errorf("get decision %q: %w", reference, err)
	}

	record.Markdown = content
	return record, nil
}

func (g *Graph) Add(path, markdown string) error {
	record, err := d.New(path)
	if err != nil {
		return fmt.Errorf("add decision %q: %w", path, err)
	}

	if strings.TrimSpace(markdown) == "" {
		return fmt.Errorf("add decision %q: markdown must not be blank", path)
	}

	if err := g.store.CreateFile(record.ADRRelativePath(), markdown); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("add decision %q: decision already exists: %w", record.Path, err)
		}
		return fmt.Errorf("add decision %q: %w", record.Path, err)
	}
	return nil
}
