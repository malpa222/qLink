package record

import (
	"strings"
	"time"
)

type Record struct {
	Name       string         `json:"name"`
	CreatedAt  int64          `json:"created_at"`
	ModifiedAt int64          `json:"modified_at"`
	Title      string         `json:"title"`
	Tags       []string       `json:"tags"`
	Context    string         `json:"context"`
	Decision   string         `json:"decision"`
	Related    []Relationship `json:"related,omitempty"`
}

func NewRecord(title string, context string, decision string, tags []string) Record {
	name := strings.ToLower(strings.TrimSpace(title))
	name = strings.ReplaceAll(name, " ", "-")

	return Record{
		Name:       name,
		CreatedAt:  time.Now().Unix(),
		ModifiedAt: time.Now().Unix(),
		Tags:       tags,
		Title:      title,
		Context:    context,
		Decision:   decision,
		Related:    []Relationship{},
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
