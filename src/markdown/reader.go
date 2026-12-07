package markdown

import "os"

type Reader struct {
	root *os.Root
}

func Open(repo, directory string) (*Reader, error) {
	checkout, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer checkout.Close()

	root, err := checkout.OpenRoot(directory)
	if err != nil {
		return nil, err
	}

	return &Reader{root: root}, nil
}

func (r *Reader) Close() error {
	return r.root.Close()
}

func (r *Reader) ReadFile(name string) (string, error) {
	data, err := r.root.ReadFile(name)
	return string(data), err
}
