package markdown

import (
	"errors"
	"os"

	"open-adr/src/decision"
)

type Reader struct {
	root *os.Root
}

func Open(repo string) (*Reader, error) {
	checkout, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer checkout.Close()

	root, err := checkout.OpenRoot(decision.Directory)
	if err != nil {
		return nil, err
	}

	return &Reader{root: root}, nil
}

func (r *Reader) Close() error {
	return r.root.Close()
}

func (r *Reader) ReadDecision(name string) (string, error) {
	data, err := r.root.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("decision not found")
	}

	return string(data), err
}
