package internal

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

type resolutionCacheProbe struct{}

func TestResolutionCacheConcurrentWaitCleansGraph(t *testing.T) {
	graph := core.New[*resolutionWaitGraph]()
	cache := core.New[*resolutionCache](graph, core.New[*ServiceTracker]())
	key := &nodeLocation{Key: 1, Location: Singleton}
	const workers = 8
	start := make(chan struct{})
	values := make(chan any, workers)
	var calls int32
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wait.Done()
			<-start
			values <- cache.GetOrCreate(key, "probe", graph.newAttempt(), true, func() any {
				atomic.AddInt32(&calls, 1)
				time.Sleep(10 * time.Millisecond)
				return &resolutionCacheProbe{}
			})
		}()
	}
	close(start)
	wait.Wait()
	close(values)

	var first any
	for value := range values {
		if first == nil {
			first = value
		}
		if value != first {
			t.Fatal("concurrent waiters received different instances")
		}
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("factory calls = %d, want 1", got)
	}
	if got := graph.len(); got != 0 {
		t.Fatalf("wait edges after resolution = %d, want 0", got)
	}
}

func TestResolutionCacheOnlyTracksContainerOwnedValues(t *testing.T) {
	tracker := core.New[*ServiceTracker]()
	cache := core.New[*resolutionCache](core.New[*resolutionWaitGraph](), tracker)
	external := &resolutionCacheProbe{}

	cache.GetOrCreate(&nodeLocation{Key: 1, Location: Singleton}, "external", nil, false, func() any {
		return external
	})
	if got := tracker.count(); got != 0 {
		t.Fatalf("external value was tracked %d times, want 0", got)
	}
}

func TestResolutionCacheFactoryPanicCleansInFlight(t *testing.T) {
	graph := core.New[*resolutionWaitGraph]()
	cache := core.New[*resolutionCache](graph, core.New[*ServiceTracker]())
	key := &nodeLocation{Key: 2, Location: Singleton}

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected factory panic")
			}
		}()
		cache.GetOrCreate(key, "panic", graph.newAttempt(), true, func() any {
			panic("factory panic")
		})
	}()

	done := make(chan any, 1)
	go func() {
		defer func() {
			done <- cache.GetOrCreate(key, "recovery", graph.newAttempt(), true, func() any {
				return &resolutionCacheProbe{}
			})
		}()
	}()
	select {
	case value := <-done:
		if value == nil {
			t.Fatal("recovery resolution returned nil")
		}
	case <-time.After(time.Second):
		t.Fatal("factory panic left an in-flight entry behind")
	}
	if got := graph.len(); got != 0 {
		t.Fatalf("wait edges after factory panic = %d, want 0", got)
	}
}
