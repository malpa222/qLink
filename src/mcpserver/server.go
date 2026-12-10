package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	g "open-adr/src/graph"
	r "open-adr/src/record"
)

func New(graph *g.Graph) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "open-adr",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_record",
		Description: "Read a known ADR by its repo-relative Markdown path under docs/adr/.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(
		_ context.Context,
		_ *mcp.CallToolRequest,
		input struct {
			Path string `json:"path" jsonschema:"Repo-relative Markdown path under docs/adr/."`
		},
	) (*mcp.CallToolResult, r.Record, error) {
		record, err := graph.Resolve(input.Path)
		return nil, record, err
	})

	type addRecordOutput struct {
		Path string `json:"path"`
	}

	no := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_record",
		Description: "Create a new ADR from Markdown at a repo-relative path under docs/adr/. The parent directory must exist and existing files are never overwritten.",
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: &no,
			IdempotentHint:  true,
			OpenWorldHint:   &no,
		},
	}, func(
		_ context.Context,
		_ *mcp.CallToolRequest,
		input struct {
			Path     string `json:"path" jsonschema:"Repo-relative Markdown path under docs/adr/."`
			Markdown string `json:"markdown" jsonschema:"Complete, nonblank Markdown content to write unchanged."`
		},
	) (*mcp.CallToolResult, addRecordOutput, error) {
		err := graph.Add(input.Path, input.Markdown)
		return nil, addRecordOutput{Path: input.Path}, err
	})

	return server
}
