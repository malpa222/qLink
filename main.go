package main

import (
	"context"
	"log"

	"github.com/malpa222/open-adr/internal/graph"
	"github.com/malpa222/open-adr/internal/mcp"
)

func main() {
	if err := graph.Init(); err != nil {
		log.Fatal(err)
	}

	if err := mcp.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
