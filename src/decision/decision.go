package decision

import (
	"errors"
	"io/fs"
	"strings"
)

const Directory = "docs/adr"

type Decision struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

func ResolveReference(reference string) (string, error) {
	name, ok := strings.CutPrefix(reference, Directory+"/")

	if !ok || !fs.ValidPath(name) || !strings.HasSuffix(name, ".md") || strings.ContainsRune(name, 0) {
		return "", errors.New("expected a repo-relative .md path under " + Directory + "/")
	}

	return name, nil
}
