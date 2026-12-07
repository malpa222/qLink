package main

import (
	"os"

	"github.com/spf13/cobra"

	"open-adr/internal/command/add"
	"open-adr/internal/command/initialize"
)

const adrDir = "docs/adr"

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "open-adr",
		Short:        "Manage architecture decision records",
		SilenceUsage: true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(initialize.New(adrDir), add.New(adrDir))
	return root
}
