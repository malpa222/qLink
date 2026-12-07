package main

import (
	"context"
	"flag"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"open-adr/src/decision"
	"open-adr/src/markdown"
	"open-adr/src/mcpserver"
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
	reader, err := markdown.Open(repo, decision.Directory)
	if err != nil {
		return err
	}
	defer reader.Close()

	return mcpserver.New(reader).Run(ctx, &mcp.StdioTransport{})
}
