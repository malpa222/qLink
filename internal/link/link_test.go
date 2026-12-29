package link_test

import (
	"slices"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/link"
	"github.com/malpa222/qlink/internal/read"
	"github.com/malpa222/qlink/internal/record"
)

func TestLinkPersistsDistinctDirectedRelationships(t *testing.T) {
	t.Chdir(t.TempDir())
	target, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
	source, err := add.Add(add.Input{Title: "Publish decisions", Status: "proposed", Consequences: "Readers need repository access."})
	if err != nil {
		t.Fatal(err)
	}

	depends := record.Relationship{Type: record.DependsOn, Target: target.Name}
	extends := record.Relationship{Type: record.Extends, Target: target.Name}
	for _, rel := range []record.Relationship{depends, extends, depends} {
		got, err := link.Link(link.Input{Source: source.Name, Target: rel.Target, Type: rel.Type})
		if err != nil {
			t.Fatalf("link %q to %+v: %v", source.Name, rel, err)
		}
		if got != link.Result(rel) {
			t.Errorf("got %+v, want %+v", got, rel)
		}
	}

	result, err := read.Read(read.Input{Name: source.Name})
	if err != nil {
		t.Fatal(err)
	}
	got := result.Record
	if got == nil || len(got.Related) != 2 || !slices.Contains(got.Related, depends) || !slices.Contains(got.Related, extends) {
		t.Errorf("want exactly one of each relationship %v and %v, got %+v", depends, extends, got)
	}
	reverse, err := read.Read(read.Input{Name: target.Name})
	if err != nil {
		t.Fatal(err)
	}
	if reverse.Record == nil || len(reverse.Record.Related) != 0 {
		t.Errorf("want target without outgoing relationships, got %+v", reverse)
	}
}

func TestLinkRejectsMissingADR(t *testing.T) {
	t.Chdir(t.TempDir())
	existing, err := add.Add(add.Input{Title: "Use Markdown", Status: "accepted", Consequences: "Readable diffs."})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, source, target string }{
		{"missing source", "missing", existing.Name},
		{"missing target", existing.Name, "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := link.Input{Source: tc.source, Target: tc.target, Type: record.RelatedTo}
			_, err := link.Link(in)
			if err == nil || err.Error() != "records not found" {
				t.Fatalf("expected missing records error, got %v", err)
			}
			_, err = link.Unlink(in)
			if err == nil || err.Error() != "relationship not found" {
				t.Fatalf("expected missing relationship error, got %v", err)
			}
			missing, err := read.Read(read.Input{Name: "missing"})
			if err != nil {
				t.Fatal(err)
			}
			if missing.Record != nil {
				t.Errorf("link created missing ADR: %+v", missing)
			}
		})
	}
}
