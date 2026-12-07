package link

import (
	"errors"

	"github.com/malpa222/open-adr/internal/graph"
	"github.com/malpa222/open-adr/internal/record"
)

type Input struct {
	Source string                  `json:"source" jsonschema:"Exact name of the ADR that owns the outgoing link"`
	Target string                  `json:"target" jsonschema:"Exact name of the referenced ADR"`
	Type   record.RelationshipType `json:"type,omitempty" jsonschema:"Relationship type"`
}

type Result record.Relationship

const queryLink string = `MATCH (a:ADR {name: $source})
	MATCH (b:ADR {name: $target})
	MERGE (a)-[r:$($type)]->(b)
	RETURN r`

const queryUnlink string = `MATCH (s:ADR {name: $source})-[r:$($type)]->(t:ADR {name: $target})
	DELETE r`

func (in Input) params() *map[string]any {
	return &map[string]any{
		"source": in.Source,
		"target": in.Target,
		"type":   string(in.Type),
	}
}

func Link(in Input) (Result, error) {
	res, err := graph.Execute(queryLink, in.params())
	if err != nil {
		return Result{}, err
	}

	if len(res.Rows) == 0 {
		return Result{}, errors.New("records not found")
	}

	return Result{Type: in.Type, Target: in.Target}, nil
}

func Unlink(in Input) (Result, error) {
	res, err := graph.Execute(queryUnlink, in.params())
	if err != nil {
		return Result{}, err
	}
	if res.Stats.RelationshipsDeleted == 0 {
		return Result{}, errors.New("relationship not found")
	}

	return Result{Type: in.Type, Target: in.Target}, nil
}
