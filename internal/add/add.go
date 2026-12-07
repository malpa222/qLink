package add

import (
	"github.com/malpa222/open-adr/internal/graph"
	r "github.com/malpa222/open-adr/internal/record"
)

type Input struct {
	Title    string   `json:"title" jsonschema:"ADR title used to generate the name"`
	Context  string   `json:"context" jsonschema:"The problem and constraints"`
	Decision string   `json:"decision" jsonschema:"The chosen approach"`
	Tags     []string `json:"tags,omitempty" jsonschema:"Nonblank tags for exact matching"`
	Related  []string `json:"related,omitempty" jsonschema:"Existing ADR names to link to; unknown names are ignored"`
}

type Result struct {
	Name string `json:"name"`
}

const query = `CREATE (a:ADR {name: $name})
	SET a.title = $title, a.context = $context, a.decision = $decision,
	    a.created_at = $created_at, a.modified_at = $modified_at, a.tags = $tags
	WITH a
	UNWIND $related AS relatedName
	MATCH (b:ADR {name: relatedName})
	MERGE (a)-[:RELATED_TO]->(b)`

func Add(in Input) (Result, error) {
	record := r.NewRecord(in.Title, in.Context, in.Decision, in.Tags)

	_, err := graph.Execute(query, &map[string]any{
		"name":        record.Name,
		"created_at":  record.CreatedAt,
		"modified_at": record.ModifiedAt,
		"related":     in.Related,
		"title":       record.Title,
		"tags":        record.Tags,
		"context":     record.Context,
		"decision":    record.Decision,
	})

	if err != nil {
		return Result{}, err
	}

	return Result{Name: record.Name}, nil
}
