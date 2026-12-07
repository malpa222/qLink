package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"open-adr/src/decision"
)

type getDecisionInput struct {
	Path string `json:"path" jsonschema:"Repo-relative Markdown path under docs/adr/."`
}

type getDecisionOutput struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

func New(reader decision.Reader) *mcp.Server {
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
		input getDecisionInput,
	) (*mcp.CallToolResult, getDecisionOutput, error) {
		record, err := decision.GetDecision(reader, input.Path)

		return nil, getDecisionOutput{
			Path:     record.Path,
			Markdown: record.Markdown,
		}, err
	})

	return server
}
