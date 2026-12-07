package initialize

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"open-adr/internal/graph"
)

func New(adrDir string) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize the ADR directory and local Relate graph",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := os.MkdirAll(adrDir, 0o755); err != nil {
				return err
			}
			if err := graph.Init(adrDir); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), adrDir)
			return err
		},
	}
}
