package store

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
)

type Store struct {
	root *os.Root
}

func Open(repo, directory string) (*Store, error) {
	checkout, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer checkout.Close()

	root, err := checkout.OpenRoot(directory)
	if err != nil {
		return nil, err
	}

	return &Store{root: root}, nil
}

func (s *Store) Close() error {
	return s.root.Close()
}

func (s *Store) ReadFile(name string) (string, error) {
	data, err := s.root.ReadFile(name)
	return string(data), err
}

// CreateFile publishes the complete contents without replacing an existing entry.
func (s *Store) CreateFile(name, markdown string) (err error) {
	dir, base := filepath.Split(name)
	if !filepath.IsLocal(name) || base == "" || base == "." || base == ".." {
		return &os.PathError{Op: "create", Path: name, Err: os.ErrInvalid}
	}

	parent := s.root
	if dir != "" {
		parent, err = s.root.OpenRoot(dir)
		if err != nil {
			return err
		}
		defer parent.Close()
	}

	staged := ".adr-" + rand.Text() + ".tmp"
	file, err := parent.OpenFile(staged, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if cleanupErr := parent.Remove(staged); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}()

	_, writeErr := file.WriteString(markdown)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}

	return parent.Link(staged, base)
}
