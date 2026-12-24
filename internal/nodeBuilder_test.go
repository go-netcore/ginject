package internal

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type nodeBuilderSnapshotService struct{}

type nodeBuilderSliceElement struct{}

type nodeBuilderSliceAndDirectConsumer struct{}

func (*nodeBuilderSliceAndDirectConsumer) Ctor_(
	items []*nodeBuilderSliceElement,
	item *nodeBuilderSliceElement) {
}

type nodeBuilderSliceCycle struct{}

func (*nodeBuilderSliceCycle) Ctor_(items []*nodeBuilderSliceCycle) {}

func TestNodeBuilderSnapshotsRegistrationDescriptors(t *testing.T) {
	serviceType := core.TypeOf[nodeBuilderSnapshotService]()
	descriptors := collection.List[*ServiceDescriptor]{}
	descriptors.Ctor()
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor__(serviceType, func(core.IServiceProvider) any { return 1 }, Singleton)
	descriptors.Add(descriptor)

	builder := &nodeBuilder{}
	builder.Ctor_(&descriptors)
	descriptor.Ctor__(serviceType, func(core.IServiceProvider) any { return 2 }, Singleton)

	relation := &nodeRelation{}
	relation.Ctor()
	node := builder.GetNode(serviceType, relation, 0)
	if node == nil {
		t.Fatal("node was not built")
	}
	if got := node.ImplementationFactory()(nil); got != 1 {
		t.Fatalf("builder observed post-build descriptor mutation: %v", got)
	}
}

func TestNodeBuilderAllowsSliceAndDirectDependencyOnSameType(t *testing.T) {
	elementType := core.TypeOf[*nodeBuilderSliceElement]()
	consumerType := core.TypeOf[*nodeBuilderSliceAndDirectConsumer]()
	descriptors := collection.List[*ServiceDescriptor]{}
	descriptors.Ctor()
	elementDescriptor := &ServiceDescriptor{}
	elementDescriptor.Ctor_(elementType, elementType, Singleton)
	consumerDescriptor := &ServiceDescriptor{}
	consumerDescriptor.Ctor_(consumerType, consumerType, Singleton)
	descriptors.Add(elementDescriptor)
	descriptors.Add(consumerDescriptor)

	builder := &nodeBuilder{}
	builder.Ctor_(&descriptors)
	relation := &nodeRelation{}
	relation.Ctor()
	node := builder.GetNode(consumerType, relation, 0)
	if node == nil {
		t.Fatal("consumer node was not built")
	}
	if len(relation._map) != 0 {
		t.Fatalf("dependency relation leaked %d entries after building", len(relation._map))
	}
}

func TestNodeBuilderDetectsCycleThroughServiceSlice(t *testing.T) {
	cycleType := core.TypeOf[*nodeBuilderSliceCycle]()
	descriptors := collection.List[*ServiceDescriptor]{}
	descriptors.Ctor()
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor_(cycleType, cycleType, Singleton)
	descriptors.Add(descriptor)

	builder := &nodeBuilder{}
	builder.Ctor_(&descriptors)
	relation := &nodeRelation{}
	relation.Ctor()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("cycle through service slice did not panic")
		}
		message := fmt.Sprint(recovered)
		if !strings.Contains(message, "circular dependency") {
			t.Fatalf("unexpected cycle panic: %s", message)
		}
		if len(relation._map) != 0 {
			t.Fatalf("dependency relation leaked %d entries after cycle panic", len(relation._map))
		}
	}()
	builder.GetNode(cycleType, relation, 0)
}

func TestConstructionDepthIsLocalUnderConcurrency(t *testing.T) {
	const workers = 2048
	start := make(chan struct{})
	var wait sync.WaitGroup
	var panics int32
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wait.Done()
			defer func() {
				if recover() != nil {
					atomic.AddInt32(&panics, 1)
				}
			}()
			<-start
			checkConstructionDepth(0)
		}()
	}
	close(start)
	wait.Wait()
	if got := atomic.LoadInt32(&panics); got != 0 {
		t.Fatalf("independent one-level builds panicked %d times", got)
	}
}

func TestConstructionDepthLimitStillFailsFast(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected construction depth limit panic")
		}
	}()
	checkConstructionDepth(_max_stack)
}
