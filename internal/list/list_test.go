package list_test

import (
	"reflect"
	"testing"

	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/list"
	"github.com/malpa222/qlink/internal/record"
)

func TestListByModificationTime(t *testing.T) {
	t.Chdir(t.TempDir())
	_, err := graph.Execute(`CREATE (:ADR {name: $first, created_at: 1, modified_at: 2, tags: $tags}),
		(:ADR {name: $second, created_at: 2, modified_at: 1})`,
		&map[string]any{"first": "use-git", "second": "use-markdown", "tags": []string{"vcs"}})

	if err != nil {
		t.Fatal(err)
	}
	want := []record.Record{
		{Name: "use-git", ModifiedAt: 2, Content: record.Content{Scopes: []string{}, Tags: []string{"vcs"}}, Related: []record.Relationship{}},
		{Name: "use-markdown", ModifiedAt: 1, Content: record.Content{Scopes: []string{}, Tags: []string{}}, Related: []record.Relationship{}},
	}
	for _, limit := range []uint{0, 1, 3} {
		got, err := list.List(list.Input{Limit: &limit})
		if err != nil {
			t.Fatal(err)
		}
		expected := want[:min(int(limit), len(want))]
		if !reflect.DeepEqual(got.Records, expected) {
			t.Errorf("limit %d: got %+v, want %+v", limit, got.Records, expected)
		}
	}
}
