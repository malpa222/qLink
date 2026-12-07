package search

import "github.com/malpa222/open-adr/internal/graph"

type Input struct {
	Phrase string   `json:"phrase" jsonschema:"Full-text query supporting quoted phrases, field filters (title:git), wildcards, AND, OR and NOT"`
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
	RETURN adr.name AS name, score
	ORDER BY score DESC, name`

// https://relatedb.ai/docs/guides/cypher/full-text-and-hybrid-search/#match-part-of-a-word-a-typo-or-an-accent
//
//	?       Match exactly one character.
//	*       Match zero or more characters.
//	~       Allow up to two spelling edits (~1 for one).
//	^N      Multiply this term's score by N.
//	:       Search only the named property (title:redis).
//	"..."   Match consecutive words in order.
//	AND     Require both terms.
//	OR      Require at least one term (default).
//	NOT     Exclude a term.
func Search(in Input) (Result, error) {
	var limit uint

	if in.Limit == nil {
		limit = 10
	} else {
		limit = *in.Limit
	}

	res, err := graph.Execute(query, &map[string]any{
		"phrase": in.Phrase,
		"tags":   in.Tags,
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
