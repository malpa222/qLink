package add

import (
	"errors"
	"strings"

	"github.com/malpa222/qlink/internal/config"
	"github.com/malpa222/qlink/internal/graph"
	r "github.com/malpa222/qlink/internal/record"
)

type Input struct {
	Title        string   `json:"title" jsonschema:"ADR title used to generate the name"`
	Status       string   `json:"status" jsonschema:"Current state of the decision"`
	Context      string   `json:"context" jsonschema:"The problem and constraints"`
	Decision     string   `json:"decision" jsonschema:"The chosen approach"`
	Consequences string   `json:"consequences" jsonschema:"Benefits and trade-offs of the decision"`
	Scopes       []string `json:"scopes,omitempty" jsonschema:"Scope names returned by the scopes tool"`
	Tags         []string `json:"tags,omitempty" jsonschema:"Nonblank tags for exact matching"`
	Related      []string `json:"related,omitempty" jsonschema:"Existing ADR names to link to; unknown names are ignored"`
}

type Result struct {
	Name string `json:"name"`
}

const query = `CREATE (a:ADR {name: $name})
	SET a.title = $title, a.status = $status, a.context = $context,
	    a.decision = $decision, a.consequences = $consequences,
	    a.created_at = $created_at, a.modified_at = $modified_at,
	    a.tags = $tags, a.scopes = $scopes
	WITH a
	UNWIND $related AS relatedName
	MATCH (b:ADR {name: relatedName})
	MERGE (a)-[:RELATED_TO]->(b)`

func Add(in Input) (Result, error) {
	if in.Status != r.Proposed && in.Status != r.Accepted && in.Status != r.Rejected {
		return Result{}, errors.New("status must be proposed, accepted, or rejected")
	}
	if strings.TrimSpace(in.Consequences) == "" {
		return Result{}, errors.New("consequences must not be blank")
	}

	if err := config.ValidateScopes(in.Scopes); err != nil {
		return Result{}, err
	}

	record := r.New(r.Content{
		Title:        in.Title,
		Status:       in.Status,
		Context:      in.Context,
		Decision:     in.Decision,
		Consequences: in.Consequences,
		Tags:         in.Tags,
		Scopes:       in.Scopes,
	})

	_, err := graph.Execute(query, &map[string]any{
		"name":         record.Name,
		"created_at":   record.CreatedAt,
		"modified_at":  record.ModifiedAt,
		"related":      in.Related,
		"title":        record.Content.Title,
		"tags":         record.Content.Tags,
		"scopes":       record.Content.Scopes,
		"status":       record.Content.Status,
		"context":      record.Content.Context,
		"decision":     record.Content.Decision,
		"consequences": record.Content.Consequences,
	})

	if err != nil {
		return Result{}, err
	}

	return Result{Name: record.Name}, nil
}
