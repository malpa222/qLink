package add

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
)

var slugSeparator = regexp.MustCompile(`[^\p{L}\p{N}\p{M}]+`)

func New(adrDir string) *cobra.Command {
	return &cobra.Command{
		Use:   "add TITLE",
		Short: "Create a Markdown decision record in " + adrDir,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title := strings.TrimSpace(args[0])
			if strings.IndexFunc(title, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) < 0 || strings.ContainsAny(title, "\r\n") {
				return fmt.Errorf("title must be a single line with a letter or number")
			}
			slug := strings.Trim(slugSeparator.ReplaceAllString(strings.ToLower(title), "-"), "-")
			path := filepath.Join(adrDir, slug+".md")
			file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
			if os.IsNotExist(err) {
				return fmt.Errorf("initialize %s with open-adr init: %w", adrDir, err)
			}
			if err != nil {
				return err
			}
			_, writeErr := fmt.Fprintf(file, "# %s\n\n## Status\n\nProposed\n\n## Context\n\n## Decision\n\n## Consequences\n", title)
			closeErr := file.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return closeErr
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
			return err
		},
	}
}
