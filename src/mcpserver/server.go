package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"open-adr/src/decision"
	"open-adr/src/markdown"
)

type getDecisionInput struct {
	Path string `json:"path" jsonschema:"Repo-relative Markdown path under docs/adr/."`
}

type getDecisionOutput struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

func New(reader *markdown.Reader) *mcp.Server {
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
		name, err := decision.ResolveReference(input.Path)
		if err != nil {
			return nil, getDecisionOutput{}, err
		}

		content, err := reader.ReadFile(name)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				err = errors.New("decision not found")
			}

			return nil, getDecisionOutput{}, fmt.Errorf("get decision %q: %w", input.Path, err)
		}

		return nil, getDecisionOutput{
			Path:     input.Path,
			Markdown: content,
		}, nil
	})

	return server
}
