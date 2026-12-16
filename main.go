package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/mcp"
)

const usage = `Usage: qlink [--project DIR]

Serve MCP over stdio using docs/adr under DIR (default: current directory).`

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		fmt.Println(usage)
		return nil
	case len(args) == 2 && args[0] == "--project":
		if err := os.Chdir(args[1]); err != nil {
			return err
		}
	case len(args) != 0:
		return fmt.Errorf("invalid arguments\n%s", usage)
	}

	if err := graph.Init(); err != nil {
		return err
	}
	return mcp.Run(context.Background())
}
