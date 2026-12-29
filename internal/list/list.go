package list

import (
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/record"
)

type Input struct {
	Limit *uint `json:"limit,omitempty" jsonschema:"Maximum records to return (default 10; zero returns none)"`
}

type Result struct {
	Records []record.Record `json:"records"`
}

const query string = `MATCH (a:ADR)
	RETURN a.name, a.modified_at, a.tags, a.scopes
	ORDER BY a.modified_at DESC, a.name LIMIT $limit`

func List(in Input) (Result, error) {
	var limit uint

	if in.Limit == nil {
		limit = 10
	} else {
		limit = *in.Limit
	}

	res, err := graph.Execute(query, &map[string]any{
		"limit": limit,
	})

	if err != nil {
		return Result{}, err
	}

	records := make([]record.Record, len(res.Rows))
	for i, row := range res.Rows {
		records[i] = record.Record{
			Name:       row[0].(string),
			ModifiedAt: row[1].(int64),
			Content: record.Content{
				Tags:   graph.DecodeList(row[2]),
				Scopes: graph.DecodeList(row[3]),
			},
			Related: []record.Relationship{},
		}
	}

	return Result{Records: records}, nil
}
