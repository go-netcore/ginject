package internal

import (
	"sync/atomic"
	"testing"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type engineScopeTestCallback struct{}

func (*engineScopeTestCallback) OnCreate(IVisitNode) {}

func (*engineScopeTestCallback) OnResolve(core.Type, core.IServiceScope) {}

type engineScopeTestService struct {
	disposed int32
}

func (*engineScopeTestService) Ctor() {}

func (t *engineScopeTestService) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}

func TestEngineScopeResolvesAndDisposesOwnedServices(t *testing.T) {
	serviceType := core.TypeOf[*engineScopeTestService]()
	descriptors := collection.List[*ServiceDescriptor]{}
	descriptors.Ctor()
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor_(serviceType, serviceType, Scope)
	descriptors.Add(descriptor)

	engine := &Engine4Dynamic{}
	engine.Ctor_(&descriptors, &engineScopeTestCallback{})
	scope := engine.CreateScope()
	service := scope.ServiceProvider().GetRequiredService(serviceType).(*engineScopeTestService)
	if service == nil {
		t.Fatal("scoped service was not resolved")
	}

	disposable, ok := scope.(core.IDisposable)
	if !ok {
		t.Fatal("engine scope does not implement core.IDisposable")
	}
	disposable.Dispose()
	if got := atomic.LoadInt32(&service.disposed); got != 1 {
		t.Fatalf("scoped service disposed %d times, want 1", got)
	}
	disposable.Dispose()
	if got := atomic.LoadInt32(&service.disposed); got != 1 {
		t.Fatalf("repeated scope Dispose changed count to %d", got)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("closed scope accepted a new resolution")
		}
	}()
	scope.ServiceProvider().GetRequiredService(serviceType)
}
