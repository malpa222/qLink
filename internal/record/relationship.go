package record

type RelationshipType string

const (
	RelatedTo  RelationshipType = "RELATED_TO"
	Supersedes RelationshipType = "SUPERSEDES"
	DependsOn  RelationshipType = "DEPENDS_ON"
	Extends    RelationshipType = "EXTENDS"
	Conflicts  RelationshipType = "CONFLICTS"
)

type Relationship struct {
	Type   RelationshipType `json:"type"`
	Target string           `json:"target"`
}

func NewRelationship(reltype RelationshipType, target string) Relationship {
	return Relationship{
		Type:   reltype,
		Target: target,
	}
}
