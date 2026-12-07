package impact

import (
	"github.com/malpa222/open-adr/internal/graph"
)

type In struct {
	Name string `json:"name"`
}

type Result struct {
	Neighbors []Neighbor
}

type Neighbor struct {
	Source       string `json:"source"`
	Relationship string `json:"relationship"`
	Target       string `json:"target"`
}

const query string = `MATCH (a:ADR {name: $name})-[r]-(b:ADR)
RETURN startNode(r).name AS source, type(r) AS relationship, endNode(r).name AS target`

func Impact(name string) (Result, error) {
	res, err := graph.Execute(query, &map[string]any{
		"name": name,
	})

	if err != nil {
		return Result{}, err
	}

	results := make([]Neighbor, len(res.Rows))
	for i, row := range res.Rows {
		results[i] = Neighbor{
			Source:       row[0].(string),
			Relationship: row[1].(string),
			Target:       row[2].(string),
		}
	}

	return Result{Neighbors: results}, nil
}
