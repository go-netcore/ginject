// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type dynamicCompilerDependency struct {
	value string
}

func (*dynamicCompilerDependency) Ctor() {}

func (t *dynamicCompilerDependency) Value() string { return t.value }

type dynamicCompilerService struct {
	dependency *dynamicCompilerDependency
}

func (*dynamicCompilerService) Ctor() {}

func (t *dynamicCompilerService) Ctor_(dependency *dynamicCompilerDependency) {
	t.dependency = dependency
}

type dynamicCompilerPlainValue struct {
	value int32
}

type dynamicCompilerPlainPointer struct {
	value int32
}

type dynamicCompilerElement interface {
	ID() int
}

type dynamicCompilerElementA struct {
	id int
}

func (*dynamicCompilerElementA) Ctor() {}

func (t *dynamicCompilerElementA) ID() int { return t.id }

type dynamicCompilerElementB struct {
	id int
}

func (*dynamicCompilerElementB) Ctor() {}

func (t *dynamicCompilerElementB) ID() int { return t.id }

type dynamicCompilerSliceConsumer struct {
	items []dynamicCompilerElement
}

func (*dynamicCompilerSliceConsumer) Ctor() {}

func (t *dynamicCompilerSliceConsumer) Ctor_(items []dynamicCompilerElement) {
	t.items = items
}

type dynamicCompilerNullableElement interface {
	NullableID() int
}

type dynamicCompilerTransient struct {
	id int32
}

func (*dynamicCompilerTransient) Ctor() {}

type dynamicCompilerScoped struct {
	id int32
}

func (*dynamicCompilerScoped) Ctor() {}

type dynamicCompilerCycleA struct{}

type dynamicCompilerCycleB struct{}

func newDynamicCompilerTestDescriptors() *collection.List[*ServiceDescriptor] {
	descriptors := &collection.List[*ServiceDescriptor]{}
	descriptors.Ctor()
	return descriptors
}

func addDynamicCompilerDescriptor(descriptors *collection.List[*ServiceDescriptor], descriptor *ServiceDescriptor) {
	descriptors.Add(descriptor)
}

func newDynamicCompilerTestEngine(descriptors *collection.List[*ServiceDescriptor]) *Engine4Dynamic {
	engine := &Engine4Dynamic{}
	engine.Ctor_(descriptors, &engineScopeTestCallback{})
	return engine
}

func TestDynamicCompilerResolvesConstructorsLifetimesAndSlices(t *testing.T) {
	descriptors := newDynamicCompilerTestDescriptors()
	dependencyType := core.TypeOf[*dynamicCompilerDependency]()
	serviceType := core.TypeOf[*dynamicCompilerService]()
	transientType := core.TypeOf[*dynamicCompilerTransient]()
	scopedType := core.TypeOf[*dynamicCompilerScoped]()
	elementType := core.TypeOf[dynamicCompilerElement]()
	consumerType := core.TypeOf[*dynamicCompilerSliceConsumer]()
	nullableType := core.TypeOf[dynamicCompilerNullableElement]()

	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).SingletonByFactory(dependencyType, func(core.IServiceProvider) any {
		return &dynamicCompilerDependency{value: "dependency"}
	}))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Singleton(serviceType, serviceType))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Transient(transientType, transientType))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Scoped(scopedType, scopedType))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).SingletonByFactory(elementType, func(core.IServiceProvider) any {
		return &dynamicCompilerElementA{id: 1}
	}))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).SingletonByFactory(elementType, func(core.IServiceProvider) any {
		return &dynamicCompilerElementB{id: 2}
	}))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Singleton(consumerType, consumerType))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).TransientByFactory(nullableType, func(core.IServiceProvider) any {
		return nil
	}))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Transient(core.TypeOf[dynamicCompilerPlainValue](), core.TypeOf[dynamicCompilerPlainValue]()))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).Transient(core.TypeOf[*dynamicCompilerPlainPointer](), core.TypeOf[*dynamicCompilerPlainPointer]()))

	engine := newDynamicCompilerTestEngine(descriptors)
	defer engine.Root.Dispose()

	dependency := engine.GetRequiredService(dependencyType).(*dynamicCompilerDependency)
	service := engine.GetRequiredService(serviceType).(*dynamicCompilerService)
	if service.dependency != dependency {
		t.Fatal("constructor dependency was not resolved by the compiled resolver")
	}
	if got := engine.GetRequiredService(dependencyType).(*dynamicCompilerDependency); got != dependency {
		t.Fatal("singleton resolver did not reuse the cached instance")
	}

	firstTransient := engine.GetRequiredService(transientType).(*dynamicCompilerTransient)
	secondTransient := engine.GetRequiredService(transientType).(*dynamicCompilerTransient)
	if firstTransient == secondTransient {
		t.Fatal("transient resolver returned the same instance")
	}

	firstScope := engine.CreateScope()
	secondScope := engine.CreateScope()
	defer firstScope.(core.IDisposable).Dispose()
	defer secondScope.(core.IDisposable).Dispose()
	firstScoped := firstScope.ServiceProvider().GetRequiredService(scopedType).(*dynamicCompilerScoped)
	secondScoped := secondScope.ServiceProvider().GetRequiredService(scopedType).(*dynamicCompilerScoped)
	if firstScoped == secondScoped {
		t.Fatal("scoped services shared an instance across scopes")
	}
	if got := firstScope.ServiceProvider().GetRequiredService(scopedType).(*dynamicCompilerScoped); got != firstScoped {
		t.Fatal("scoped service was not reused within one scope")
	}

	items := engine.GetService(core.TypeOf[[]dynamicCompilerElement]()).([]dynamicCompilerElement)
	if len(items) != 2 || items[0].ID() != 1 || items[1].ID() != 2 {
		t.Fatalf("compiled slice resolver returned %#v", items)
	}
	consumer := engine.GetRequiredService(consumerType).(*dynamicCompilerSliceConsumer)
	if len(consumer.items) != 2 || consumer.items[0] != items[0] || consumer.items[1] != items[1] {
		t.Fatal("constructor slice dependency did not reuse canonical registrations")
	}
	if got := engine.GetService(core.TypeOf[[]dynamicCompilerNullableElement]()).([]dynamicCompilerNullableElement); len(got) != 1 || got[0] != nil {
		t.Fatalf("nullable slice = %#v, want one nil element", got)
	}

	value := engine.GetRequiredService(core.TypeOf[dynamicCompilerPlainValue]()).(dynamicCompilerPlainValue)
	if value.value != 0 {
		t.Fatalf("value service without constructor = %#v", value)
	}
	pointer := engine.GetRequiredService(core.TypeOf[*dynamicCompilerPlainPointer]()).(*dynamicCompilerPlainPointer)
	if pointer == nil {
		t.Fatal("pointer service without constructor returned nil")
	}

	if got := engine.GetRequiredService(core.TypeOf[core.IServiceProvider]()).(core.IServiceProvider); got == nil {
		t.Fatal("service provider node returned nil")
	}
	if got := engine.GetRequiredService(core.TypeOf[core.IServiceScopeFactory]()).(core.IServiceScopeFactory); got == nil {
		t.Fatal("scope factory node returned nil")
	}

	relation := &nodeRelation{}
	relation.Ctor()
	node := engine.NodeBuilder.GetNode(dependencyType, relation, 0)
	if engine._compiler.compile(node) == nil || engine._compiler.compile(node) == nil {
		t.Fatal("compiled resolver cache returned nil")
	}
}

func TestDynamicCompilerDetectsFactoryCycle(t *testing.T) {
	descriptors := newDynamicCompilerTestDescriptors()
	cycleA := core.TypeOf[*dynamicCompilerCycleA]()
	cycleB := core.TypeOf[*dynamicCompilerCycleB]()
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).TransientByFactory(cycleA, func(provider core.IServiceProvider) any {
		provider.GetRequiredService(cycleB)
		return &dynamicCompilerCycleA{}
	}))
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).TransientByFactory(cycleB, func(provider core.IServiceProvider) any {
		provider.GetRequiredService(cycleA)
		return &dynamicCompilerCycleB{}
	}))

	engine := newDynamicCompilerTestEngine(descriptors)
	defer engine.Root.Dispose()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("factory cycle did not panic")
		}
		if !strings.Contains(fmt.Sprint(recovered), "circular dependency") {
			t.Fatalf("unexpected factory cycle panic: %v", recovered)
		}
	}()
	engine.GetRequiredService(cycleA)
}

func TestDynamicCompilerRejectsInvalidSliceElement(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("invalid slice element did not panic")
		}
	}()
	buildServiceSlice(core.TypeOf[[]int](), []any{"invalid"})
}

func TestDynamicCompilerTracksTransientDisposal(t *testing.T) {
	descriptors := newDynamicCompilerTestDescriptors()
	serviceType := core.TypeOf[*trackedDynamicCompilerService]()
	addDynamicCompilerDescriptor(descriptors, (&ServiceDescriptor{}).TransientByFactory(serviceType, func(core.IServiceProvider) any {
		return &trackedDynamicCompilerService{}
	}))
	engine := newDynamicCompilerTestEngine(descriptors)
	scope := engine.CreateScope()
	service := scope.ServiceProvider().GetRequiredService(serviceType).(*trackedDynamicCompilerService)
	scope.(core.IDisposable).Dispose()
	if got := atomic.LoadInt32(&service.disposed); got != 1 {
		t.Fatalf("transient service disposed %d times, want 1", got)
	}
}

type trackedDynamicCompilerService struct {
	disposed int32
}

func (t *trackedDynamicCompilerService) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}
