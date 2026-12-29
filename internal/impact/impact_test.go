package impact_test

import (
	"slices"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/impact"
	"github.com/malpa222/qlink/internal/link"
	"github.com/malpa222/qlink/internal/record"
)

func TestImpactWithoutLinks(t *testing.T) {
	t.Chdir(t.TempDir())
	isolated, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{isolated.Name, "missing"} {
		t.Run(name, func(t *testing.T) {
			got, err := impact.Impact(name, 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Neighbors) != 0 {
				t.Errorf("want no neighbors, got %+v", got.Neighbors)
			}
		})
	}
}

func TestImpactPreservesDirectionAndReturnsOnlyDirectLinks(t *testing.T) {
	t.Chdir(t.TempDir())
	current, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
	older, err := add.Add(add.Input{Title: "Use plain text", Status: "rejected", Consequences: "Keep Markdown formatting."})
	if err != nil {
		t.Fatal(err)
	}
	newer, err := add.Add(add.Input{Title: "Publish decisions", Status: "proposed", Consequences: "Readers need repository access."})
	if err != nil {
		t.Fatal(err)
	}

	incoming := impact.Neighbor{Source: newer.Name, Relationship: "DEPENDS_ON", Target: current.Name}
	outgoing := impact.Neighbor{Source: current.Name, Relationship: "SUPERSEDES", Target: older.Name}
	unrelated := impact.Neighbor{Source: newer.Name, Relationship: "CONFLICTS", Target: older.Name}
	for _, edge := range []impact.Neighbor{incoming, outgoing, unrelated} {
		_, err := link.Link(link.Input{Source: edge.Source, Type: record.RelationshipType(edge.Relationship), Target: edge.Target})
		if err != nil {
			t.Fatalf("link %+v: %v", edge, err)
		}
	}

	got, err := impact.Impact(current.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Neighbors) != 2 || !slices.Contains(got.Neighbors, incoming) || !slices.Contains(got.Neighbors, outgoing) {
		t.Errorf("want only %+v and %+v, got %+v", incoming, outgoing, got.Neighbors)
	}

	all, err := impact.Impact(current.Name, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Neighbors) != 3 || !slices.Contains(all.Neighbors, unrelated) {
		t.Errorf("want all three links once around the cycle, got %+v", all.Neighbors)
	}
}
