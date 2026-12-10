package record

import (
	"errors"
	"io/fs"
	"strings"
)

const Directory = "docs/adr"

type Record struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

func New(path string) (Record, error) {
	record := Record{Path: path}
	name := record.ADRRelativePath()

	if name == path || !fs.ValidPath(name) || !strings.HasSuffix(name, ".md") || strings.ContainsRune(name, 0) {
		return Record{}, errors.New("expected a repo-relative .md path under " + Directory + "/")
	}

	return record, nil
}

func (r Record) ADRRelativePath() string {
	return strings.TrimPrefix(r.Path, Directory+"/")
}
