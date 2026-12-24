package internal

import (
	"strings"
	"testing"

	"github.com/go-netcore/core"
)

type disposalTestResource struct {
	name  string
	log   *[]string
	panic bool
}

func (t *disposalTestResource) Dispose() {
	*t.log = append(*t.log, t.name)
	if t.panic {
		panic("dispose panic " + t.name)
	}
}

type closeOnlyResource struct{}

func (*closeOnlyResource) Close() error { return nil }

func TestServiceTrackerDisposesInReverseOrderExactlyOnce(t *testing.T) {
	log := make([]string, 0)
	tracker := core.New[*ServiceTracker]()
	first := &disposalTestResource{name: "first", log: &log}
	second := &disposalTestResource{name: "second", log: &log}
	third := &disposalTestResource{name: "third", log: &log}
	tracker.Track(first)
	tracker.Track(second)
	tracker.Track(third)
	tracker.Track(second)

	tracker.Dispose()
	if got := strings.Join(log, ","); got != "third,second,first" {
		t.Fatalf("disposal order = %q", got)
	}
	tracker.Dispose()
	if got := len(log); got != 3 {
		t.Fatalf("disposal count after repeated Dispose = %d, want 3", got)
	}
}

func TestServiceTrackerContinuesAfterPanic(t *testing.T) {
	log := make([]string, 0)
	tracker := core.New[*ServiceTracker]()
	first := &disposalTestResource{name: "first", log: &log}
	second := &disposalTestResource{name: "second", log: &log, panic: true}
	third := &disposalTestResource{name: "third", log: &log}
	tracker.Track(first)
	tracker.Track(second)
	tracker.Track(third)

	tracker.Dispose()
	if got := strings.Join(log, ","); got != "third,second,first" {
		t.Fatalf("disposal order after panic = %q", got)
	}
}

func TestServiceTrackerTracksOnlyDisposableValues(t *testing.T) {
	tracker := core.New[*ServiceTracker]()
	tracker.Track(&closeOnlyResource{})
	if got := tracker.count(); got != 0 {
		t.Fatalf("close-only value was tracked %d times, want 0", got)
	}
}

func TestServiceTrackerIgnoresTrackAfterDispose(t *testing.T) {
	tracker := core.New[*ServiceTracker]()
	tracker.Dispose()
	tracker.Track(&disposalTestResource{name: "late", log: &[]string{}})
	if got := tracker.count(); got != 0 {
		t.Fatalf("resources tracked after Dispose = %d, want 0", got)
	}
}
