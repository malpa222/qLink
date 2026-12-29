package list_test

import (
	"reflect"
	"testing"

	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/list"
	"github.com/malpa222/qlink/internal/record"
	"github.com/malpa222/qlink/internal/testutil"
)

func TestListByModificationTime(t *testing.T) {
	_, first := testutil.RegisterADR(t)
	second := record.New(record.Content{Title: "Use Git"})
	second.CreatedAt = first.CreatedAt - 1
	second.ModifiedAt = first.ModifiedAt + 1
	_, err := graph.Execute(`CREATE (:ADR {name: $name, created_at: $created, modified_at: $modified})`, &map[string]any{
		"name":     second.Name,
		"created":  second.CreatedAt,
		"modified": second.ModifiedAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []record.Record{
		{Name: second.Name, ModifiedAt: second.ModifiedAt, Content: record.Content{Scopes: []string{}, Tags: []string{}}, Related: []record.Relationship{}},
		{Name: first.Name, ModifiedAt: first.ModifiedAt, Content: record.Content{Scopes: []string{}, Tags: first.Content.Tags}, Related: []record.Relationship{}},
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
