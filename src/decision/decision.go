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

func New(path string) (Decision, error) {
	record := Decision{Path: path}
	name := record.ADRRelativePath()
	if name == path || !fs.ValidPath(name) || !strings.HasSuffix(name, ".md") || strings.ContainsRune(name, 0) {
		return Decision{}, errors.New("expected a repo-relative .md path under " + Directory + "/")
	}

	return record, nil
}

func (d Decision) ADRRelativePath() string {
	return strings.TrimPrefix(d.Path, Directory+"/")
}
