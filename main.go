package main

import (
	"context"
	"flag"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	d "open-adr/src/decision"
	g "open-adr/src/graph"
	"open-adr/src/mcpserver"
	"open-adr/src/store"
)

func main() {
	repo := flag.String("repo", "", "path to the repository checkout")
	flag.Parse()

	if *repo == "" || flag.NArg() != 0 {
		log.Fatal("usage: open-adr --repo <checkout>")
	}

	if err := run(context.Background(), *repo); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, repo string) error {
	store, err := store.Open(repo, d.Directory)
	if err != nil {
		return err
	}
	defer store.Close()

	return mcpserver.New(g.New(store)).Run(ctx, &mcp.StdioTransport{})
}
