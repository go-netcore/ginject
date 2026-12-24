package internal

import (
	"testing"

	"github.com/go-netcore/core"
)

func TestResolutionWaitGraphDetectsCycleAndCleansEdges(t *testing.T) {
	graph := core.New[*resolutionWaitGraph]()
	first := graph.newAttempt()
	second := graph.newAttempt()
	third := graph.newAttempt()

	if !graph.add(first, second) {
		t.Fatal("first wait edge was rejected")
	}
	if !graph.add(second, third) {
		t.Fatal("second wait edge was rejected")
	}
	if graph.add(third, first) {
		t.Fatal("three-node wait cycle was accepted")
	}
	if got := graph.len(); got != 2 {
		t.Fatalf("wait edges after rejected cycle = %d, want 2", got)
	}
	if graph.add(first, first) {
		t.Fatal("self wait was accepted")
	}

	graph.remove(first)
	graph.remove(second)
	if got := graph.len(); got != 0 {
		t.Fatalf("wait edges after cleanup = %d, want 0", got)
	}
}
