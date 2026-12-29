package search

import (
	"github.com/malpa222/qlink/internal/config"
	"github.com/malpa222/qlink/internal/graph"
)

type Input struct {
	Phrase string   `json:"phrase" jsonschema:"Full-text query supporting quoted phrases, field filters (title:git), wildcards, AND, OR and NOT"`
	Scopes []string `json:"scopes,omitempty" jsonschema:"Require every listed scope name (exact match)"`
	Tags   []string `json:"tags,omitempty" jsonschema:"Require every listed tag (exact, case-sensitive match)"`
	Limit  *uint    `json:"limit,omitempty" jsonschema:"Maximum matches to return (default 10; zero returns none)"`
}

type Result struct {
	Hits []Hit `json:"hits"`
}

type Hit struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

const query string = `MATCH (adr:ADR)
	SEARCH adr IN (
		FULLTEXT INDEX adr_search FOR $phrase LIMIT $limit
	) SCORE AS score
	WHERE all(tag IN coalesce($tags, []) WHERE tag IN adr.tags)
	  AND all(s IN coalesce($scopes, []) WHERE s IN coalesce(adr.scopes, []))
	RETURN adr.name AS name, score
	ORDER BY score DESC, name`

func Search(in Input) (Result, error) {
	if err := config.ValidateScopes(in.Scopes); err != nil {
		return Result{}, err
	}

	var limit uint

	if in.Limit == nil {
		limit = 10
	} else {
		limit = *in.Limit
	}

	res, err := graph.Execute(query, &map[string]any{
		"phrase": in.Phrase,
		"tags":   in.Tags,
		"scopes": in.Scopes,
		"limit":  limit,
	})
	if err != nil {
		return Result{}, err
	}

	results := make([]Hit, len(res.Rows))
	for i, row := range res.Rows {
		results[i] = Hit{
			Name:  row[0].(string),
			Score: row[1].(float64),
		}
	}

	return Result{Hits: results}, nil
}
