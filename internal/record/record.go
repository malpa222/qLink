package record

import (
	"strings"
	"time"

	c "github.com/malpa222/qlink/internal/config"
)

const (
	Proposed = "proposed"
	Accepted = "accepted"
	Rejected = "rejected"
)

type Record struct {
	Name       string         `json:"name"`
	CreatedAt  int64          `json:"created_at"`
	ModifiedAt int64          `json:"modified_at"`
	Content    Content        `json:"content"`
	Related    []Relationship `json:"related,omitempty"`
}

type Content struct {
	Scopes       []c.Scope `json:"scopes,omitempty"`
	Tags         []string  `json:"tags"`
	Title        string    `json:"title"`
	Status       string    `json:"status,omitempty"`
	Context      string    `json:"context"`
	Decision     string    `json:"decision"`
	Consequences string    `json:"consequences,omitempty"`
}

func New(content Content) Record {
	name := strings.ToLower(strings.TrimSpace(content.Title))
	name = strings.ReplaceAll(name, " ", "-")

	return Record{
		Name:       name,
		CreatedAt:  time.Now().Unix(),
		ModifiedAt: time.Now().Unix(),
		Content:    content,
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
