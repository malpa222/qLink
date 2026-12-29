package search_test

import (
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/search"
)

func TestFullTextSearch(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	markdown, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs.", Context: "ADRs need readable diffs.", Decision: "Keep decisions in Markdown."})
	if err != nil {
		t.Fatal(err)
	}
	git, err := add.Add(add.Input{Title: "Use Git", Status: "accepted", Context: "Track café menus.", Decision: "Version the files.", Consequences: "Retain history."})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		phrase string
		limit  uint
		want   []string
	}{
		{"title", "GIT", 5, []string{git.Name}},
		{"context phrase", `"readable diffs"`, 5, []string{markdown.Name}},
		{"decision", "decisions", 5, []string{markdown.Name}},
		{"accent folding", "cafe", 5, []string{git.Name}},
		{"field restriction", "title:menus", 5, nil},
		{"wildcard", "mark*", 5, []string{markdown.Name}},
		{"single character", "g?t", 5, []string{git.Name}},
		{"typo", "markdowm~1", 5, []string{markdown.Name}},
		{"exclude", "use AND NOT menus", 5, []string{markdown.Name}},
		{"either title", "title:git OR title:markdown", 5, []string{git.Name, markdown.Name}},
		{"equal scores by name", "title:use", 5, []string{git.Name, markdown.Name}},
		{"boosted ranking", "title:markdown^3 title:git", 5, []string{markdown.Name, git.Name}},
		{"top result", "title:markdown^3 title:git", 1, []string{markdown.Name}},
		{"zero limit", "use", 0, nil},
		{"no matches", "kubernetes", 5, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := search.Search(search.Input{Phrase: tc.phrase, Limit: &tc.limit})
			if err != nil {
				t.Fatal(err)
			}
			got := result.Hits
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for i, name := range tc.want {
				if got[i].Name != name || got[i].Score <= 0 {
					t.Errorf("result %d: got %+v, want %q with a positive score", i, got[i], name)
				}
				if i > 0 && got[i].Score > got[i-1].Score {
					t.Errorf("scores out of order: %+v", got)
				}
			}
		})
	}
}

func TestSearchByTags(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	markdown, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs.", Tags: []string{"docs", "plain text"}})
	if err != nil {
		t.Fatal(err)
	}
	git, err := add.Add(add.Input{Title: "Use Git", Status: "accepted", Consequences: "Retain history.", Tags: []string{"docs", "vcs"}})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		phrase string
		tags   []string
		limit  uint
		want   []string
	}{
		{"shared tag", "title:use", []string{"docs"}, 5, []string{git.Name, markdown.Name}},
		{"all tags", "title:use", []string{"plain text", "docs"}, 5, []string{markdown.Name}},
		{"no partial match", "title:use", []string{"plain"}, 5, nil},
		{"case sensitive", "title:use", []string{"DOCS"}, 5, nil},
		{"filter before limit", "title:markdown^3 title:git", []string{"vcs"}, 1, []string{git.Name}},
		{"phrase must match", "title:git", []string{"plain text"}, 5, nil},
		{"zero limit", "title:use", []string{"docs"}, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := search.Search(search.Input{Phrase: tc.phrase, Tags: tc.tags, Limit: &tc.limit})
			if err != nil {
				t.Fatal(err)
			}
			got := result.Hits
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for i, name := range tc.want {
				if got[i].Name != name || got[i].Score <= 0 {
					t.Errorf("result %d: got %+v, want %q with a positive score", i, got[i], name)
				}
			}
		})
	}
}

func TestFullTextSearchRejectsInvalidBoost(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	if _, err := search.Search(search.Input{Phrase: "markdown^"}); err == nil {
		t.Fatal("expected an error for a boost without a multiplier")
	}
}
