package read

import (
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/record"
)

type Input struct {
	Name string `json:"name" jsonschema:"Exact ADR name returned by add or list"`
}

type Result struct {
	Record *record.Record `json:"record"`
}

const query string = `MATCH (a:ADR {name: $name})
	WITH a ORDER BY a.created_at DESC LIMIT 1
	OPTIONAL MATCH (a)-[r]->(b:ADR)
	RETURN a.name, a.created_at, a.modified_at, a.title, coalesce(a.status, ''),
		a.context, a.decision, coalesce(a.consequences, ''),
 		collect(CASE WHEN r IS NOT NULL
   			THEN {type: type(r), target: b.name}
		END), a.tags, a.scopes`

func Read(in Input) (Result, error) {
	res, err := graph.Execute(query, &map[string]any{
		"name": in.Name,
	})
	if err != nil {
		return Result{}, err
	}
	if len(res.Rows) == 0 {
		return Result{}, nil
	}

	row := res.Rows[0]

	items := row[8].([]any)
	related := make([]record.Relationship, len(items))
	for i, item := range items {
		rel := item.(map[string]any)
		related[i] = record.Relationship{
			Type:   record.RelationshipType(rel["type"].(string)),
			Target: rel["target"].(string),
		}
	}

	adr := &record.Record{
		Name:       row[0].(string),
		CreatedAt:  row[1].(int64),
		ModifiedAt: row[2].(int64),
		Related:    related,
		Content: record.Content{
			Title:        row[3].(string),
			Status:       row[4].(string),
			Context:      row[5].(string),
			Decision:     row[6].(string),
			Consequences: row[7].(string),
			Scopes:       graph.DecodeList(row[10]),
			Tags:         graph.DecodeList(row[9]),
		},
	}

	return Result{Record: adr}, nil
}
