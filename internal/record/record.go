package record

import (
	"strings"
	"time"
)

const (
	Proposed = "proposed"
	Accepted = "accepted"
	Rejected = "rejected"
)

type Record struct {
	Name         string         `json:"name"`
	CreatedAt    int64          `json:"created_at"`
	ModifiedAt   int64          `json:"modified_at"`
	Title        string         `json:"title"`
	Tags         []string       `json:"tags"`
	Status       string         `json:"status,omitempty"`
	Context      string         `json:"context"`
	Decision     string         `json:"decision"`
	Consequences string         `json:"consequences,omitempty"`
	Related      []Relationship `json:"related,omitempty"`
}

func NewRecord(title, status, context, decision, consequences string, tags []string) Record {
	name := strings.ToLower(strings.TrimSpace(title))
	name = strings.ReplaceAll(name, " ", "-")

	return Record{
		Name:         name,
		CreatedAt:    time.Now().Unix(),
		ModifiedAt:   time.Now().Unix(),
		Tags:         tags,
		Title:        title,
		Status:       status,
		Context:      context,
		Decision:     decision,
		Consequences: consequences,
		Related:      []Relationship{},
	}
}

func DecodeTags(value any) []string {
	items, _ := value.([]any)
	tags := make([]string, len(items))

	for i, item := range items {
		tags[i] = item.(string)
	}

	return tags
}
