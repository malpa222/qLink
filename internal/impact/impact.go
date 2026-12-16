package impact

import (
	"errors"

	"github.com/malpa222/open-adr/internal/graph"
)

type In struct {
	Name  string `json:"name"`
	Limit *int   `json:"limit,omitempty" jsonschema:"Maximum hops in either direction (default 1; zero follows all reachable links)"`
}

type Result struct {
	Neighbors []Neighbor
}

type Neighbor struct {
	Source       string `json:"source"`
	Relationship string `json:"relationship"`
	Target       string `json:"target"`
}

const query = `UNWIND $names AS name
MATCH (a:ADR {name: name})-[r]-(b:ADR)
RETURN startNode(r).name, type(r), endNode(r).name, b.name`

func Impact(name string, depth int) (Result, error) {
	if depth < 0 {
		return Result{}, errors.New("limit must not be negative")
	}

	// Expand each ADR once, even when multiple paths lead to it.
	frontier := []string{name}
	visited := map[string]bool{name: true}
	seen := make(map[Neighbor]bool)
	neighbors := []Neighbor{}
	for hop := 1; len(frontier) > 0; hop++ {
		res, err := graph.Execute(query, &map[string]any{"names": frontier})
		if err != nil {
			return Result{}, err
		}

		frontier = frontier[:0]
		for _, row := range res.Rows {
			edge := Neighbor{
				Source:       row[0].(string),
				Relationship: row[1].(string),
				Target:       row[2].(string),
			}
			if !seen[edge] {
				seen[edge] = true
				neighbors = append(neighbors, edge)
			}
			next := row[3].(string)
			if hop != depth && !visited[next] {
				visited[next] = true
				frontier = append(frontier, next)
			}
		}
	}
	return Result{Neighbors: neighbors}, nil
}
