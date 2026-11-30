package graph

import "testing"

func TestEntryPointsReturnDoesNotExposeBackingArray(t *testing.T) {
	g := LinkerGraph{entryPoints: []EntryPoint{{OutputPath: "entry.js", SourceIndex: 1}}}
	entryPoints := g.EntryPoints()
	entryPoints[0].SourceIndex = 2
	if got := g.EntryPoints()[0].SourceIndex; got != 1 {
		t.Fatalf("mutating the returned entry point changed the graph: got source index %d, want 1", got)
	}
}
