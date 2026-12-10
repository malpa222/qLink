package graph

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	r "open-adr/src/record"
	"open-adr/src/store"
)

type Graph struct {
	store *store.Store
}

func New(store *store.Store) *Graph {
	return &Graph{store: store}
}

func (g *Graph) Resolve(reference string) (r.Record, error) {
	record, err := r.New(reference)
	if err != nil {
		return r.Record{}, err
	}

	content, err := g.store.ReadFile(record.ADRRelativePath())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			err = errors.New("record not found")
		}

		return r.Record{}, fmt.Errorf("get record %q: %w", reference, err)
	}

	record.Markdown = content
	return record, nil
}

func (g *Graph) Add(path, markdown string) error {
	record, err := r.New(path)
	if err != nil {
		return fmt.Errorf("add record %q: %w", path, err)
	}

	if strings.TrimSpace(markdown) == "" {
		return fmt.Errorf("add record %q: markdown must not be blank", path)
	}

	if err := g.store.CreateFile(record.ADRRelativePath(), markdown); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("add record %q: record already exists: %w", record.Path, err)
		}
		return fmt.Errorf("add record %q: %w", record.Path, err)
	}
	return nil
}
