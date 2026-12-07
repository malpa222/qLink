package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	d "open-adr/src/decision"
	g "open-adr/src/graph"
)

func New(graph *g.Graph) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "open-adr",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_decision",
		Description: "Read a known ADR by its repo-relative Markdown path under docs/adr/.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(
		_ context.Context,
		_ *mcp.CallToolRequest,
		input struct {
			Path string `json:"path" jsonschema:"Repo-relative Markdown path under docs/adr/."`
		},
	) (*mcp.CallToolResult, d.Decision, error) {
		record, err := graph.Resolve(input.Path)
		return nil, record, err
	})

	return server
}
