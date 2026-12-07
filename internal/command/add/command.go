package add

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

//go:embed template.md
var template []byte

func New(adrDir string) *cobra.Command {
	return &cobra.Command{
		Use:   "add TITLE",
		Short: "Create a Markdown decision record and index it in the local Relate graph",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := slugify(args[0])
			path, err := copyTemplate(slug, adrDir)

			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)

			return err
		},
	}
}

func slugify(title string) string {
	title = strings.TrimSpace(title)
	title = strings.ToLower(title)
	title = strings.ReplaceAll(title, " ", "-")

	return title
}

func copyTemplate(slug string, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	filename := slug + ".md"
	path := filepath.Join(dir, filename)

	_, err := os.Stat(path)
	if err == nil {
		return "", errors.New("This ADR already exists")
	}

	dest, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dest.Close()

	nBytes, err := dest.Write(template)
	if err != nil {
		return "", err
	}

	if nBytes == 0 {
		return path, errors.New("Error copying file. Check the path.")
	}

	return filename, nil
}
