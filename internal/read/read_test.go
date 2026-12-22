package read_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/read"
	"github.com/malpa222/qlink/internal/record"
	"github.com/malpa222/qlink/internal/testutil"
)

func TestReadByName(t *testing.T) {
	_, want := testutil.RegisterADR(t)
	other := add.Input{Title: "Use Git", Status: "accepted", Consequences: "Retain history.", Related: []string{want.Name}}
	if _, err := add.Add(other); err != nil {
		t.Fatal(err)
	}

	got, err := read.Read(read.Input{Name: want.Name})
	if err != nil {
		t.Fatal(err)
	}
	if got.Record == nil || got.Record.Related == nil {
		t.Fatalf("expected an ADR with an empty relationship slice, got %#v", got)
	}
	if !reflect.DeepEqual(got.Record, &want) {
		t.Errorf("got %+v, want %+v", got.Record, want)
	}

	for _, name := range []string{"not-registered", ""} {
		missing, err := read.Read(read.Input{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		if missing.Record != nil {
			t.Errorf("read %q returned %+v", name, missing)
		}
	}
}

func TestReadOutgoingRelationships(t *testing.T) {
	_, first := testutil.RegisterADR(t)
	second, err := add.Add(add.Input{Title: "Use Git", Status: "accepted", Consequences: "Retain history."})
	if err != nil {
		t.Fatal(err)
	}
	source, err := add.Add(add.Input{
		Title:        "Publish decisions",
		Status:       "proposed",
		Consequences: "Readers need repository access.",
		Related:      []string{first.Name, "missing", first.Name},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = graph.Execute(`MATCH (a:ADR {name: $source}), (b:ADR {name: $target})
		CREATE (a)-[:DEPENDS_ON]->(b)`, &map[string]any{"source": source.Name, "target": second.Name})
	if err != nil {
		t.Fatal(err)
	}

	result, err := read.Read(read.Input{Name: source.Name})
	if err != nil {
		t.Fatal(err)
	}
	got := result.Record
	want := []record.Relationship{
		{Type: record.RelatedTo, Target: first.Name},
		{Type: record.DependsOn, Target: second.Name},
	}
	if got == nil || len(got.Related) != len(want) {
		t.Fatalf("read %q: got %+v, want relationships %v", source.Name, got, want)
	}
	for _, rel := range want {
		if !slices.Contains(got.Related, rel) {
			t.Errorf("missing %+v in %v", rel, got.Related)
		}
	}
}
