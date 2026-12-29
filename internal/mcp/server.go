package mcp

import (
	"context"
	"errors"
	"strings"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/impact"
	"github.com/malpa222/qlink/internal/link"
	"github.com/malpa222/qlink/internal/list"
	"github.com/malpa222/qlink/internal/read"
	"github.com/malpa222/qlink/internal/record"
	"github.com/malpa222/qlink/internal/scopes"
	"github.com/malpa222/qlink/internal/search"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Run(ctx context.Context) error {
	return newServer().Run(ctx, &mcp.StdioTransport{})
}

func newServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "qlink", Version: "v0.1.0"}, nil)

	addSchema, err := jsonschema.For[add.Input](nil)
	if err != nil {
		panic(err)
	}
	addSchema.Properties["status"].Enum = []any{record.Proposed, record.Accepted, record.Rejected}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "add",
		InputSchema: addSchema,
		Description: "Create an architecture decision record in docs/adr and return its name. The generated name must be unique.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in add.Input) (*mcp.CallToolResult, any, error) {
		result, err := add.Add(in)

		return nil, result, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list",
		Description: "List ADR names, scopes, tags and modification times, most recently modified first.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in list.Input) (*mcp.CallToolResult, any, error) {
		result, err := list.List(in)

		return nil, result.Records, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "read",
		Description: "Read the architecture decision record with the exact name returned by add or list.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in read.Input) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Name) == "" {
			return nil, nil, errors.New("name must not be blank")
		}

		result, err := read.Read(in)
		if err == nil && result.Record == nil {
			return nil, nil, errors.New("ADR not found")
		}

		return nil, result.Record, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "link",
		Description: "Link two existing ADRs by exact name, directed from source to target. Repeating the same link creates no duplicate.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in link.Input) (*mcp.CallToolResult, any, error) {
		result, err := link.Link(in)

		return nil, result, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "unlink",
		Description: "Remove the directed link of the specified type from source to target without deleting either ADR. Returns an error if the link does not exist.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in link.Input) (*mcp.CallToolResult, any, error) {
		result, err := link.Unlink(in)

		return nil, result, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "impact",
		Description: "Follow incoming and outgoing links from an exact ADR name up to the hop limit. Return each directed link once, or an empty list for missing or unlinked ADRs.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in impact.In) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Name) == "" {
			return nil, nil, errors.New("name must not be blank")
		}

		limit := 1
		if in.Limit != nil {
			limit = *in.Limit
		}
		result, err := impact.Impact(in.Name, limit)

		return nil, result.Neighbors, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Search ADR titles, contexts and decisions by phrase, optionally filtering by tags and scopes. Returns names ranked by score, then name.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in search.Input) (*mcp.CallToolResult, any, error) {
		result, err := search.Search(in)

		return nil, result.Hits, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "scopes",
		Description: "List scope names, descriptions and patterns from qlink.yaml.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ scopes.Input) (*mcp.CallToolResult, any, error) {
		result, err := scopes.List()

		return nil, result, err
	})

	return server
}
