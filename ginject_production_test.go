package ginject

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

type lifecycleLog struct {
	mutex sync.Mutex
	order []string
}

func (t *lifecycleLog) add(value string) {
	t.mutex.Lock()
	t.order = append(t.order, value)
	t.mutex.Unlock()
}

func (t *lifecycleLog) String() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return strings.Join(t.order, ",")
}

type scopedLifecycleDependency struct {
	log *lifecycleLog
}

func (t *scopedLifecycleDependency) Dispose() {
	t.log.add("dependency")
}

type scopedLifecycleParent struct {
	dependency *scopedLifecycleDependency
	log        *lifecycleLog
}

func (t *scopedLifecycleParent) Dispose() {
	t.log.add("parent")
}

type transientLifecycleProbe struct {
	closed int32
}

func (t *transientLifecycleProbe) Dispose() {
	atomic.AddInt32(&t.closed, 1)
}

type singletonLifecycleProbe struct {
	closed int32
}

func (t *singletonLifecycleProbe) Dispose() {
	atomic.AddInt32(&t.closed, 1)
}

type crossGoroutineA interface{ CrossGoroutineA() }
type crossGoroutineB interface{ CrossGoroutineB() }

type crossGoroutineAImpl struct{}

func (*crossGoroutineAImpl) CrossGoroutineA() {}

type crossGoroutineBImpl struct{}

func (*crossGoroutineBImpl) CrossGoroutineB() {}

type postCycleHealthyService struct{}

func (*postCycleHealthyService) Ctor() {}

type directCollectionHandler interface {
	HandlerID() int
}

type directCollectionHandlerOne struct{}

func (*directCollectionHandlerOne) Ctor() {}

func (*directCollectionHandlerOne) HandlerID() int { return 1 }

type directCollectionHandlerTwo struct {
	dependency directCollectionHandler
}

func (*directCollectionHandlerTwo) Ctor() {}

func (t *directCollectionHandlerTwo) Ctor_(dependency directCollectionHandler) {
	t.dependency = dependency
}

func (*directCollectionHandlerTwo) HandlerID() int { return 2 }

func TestCrossGoroutineFactoryCycleFailsFast(t *testing.T) {
	services := newTestCollection()
	enteredA := make(chan struct{})
	enteredB := make(chan struct{})
	var enteredAOnce sync.Once
	var enteredBOnce sync.Once
	services.AddSingletonByFactory(core.TypeOf[crossGoroutineA](), func(provider core.IServiceProvider) any {
		enteredAOnce.Do(func() { close(enteredA) })
		<-enteredB
		provider.GetRequiredService(core.TypeOf[crossGoroutineB]())
		return &crossGoroutineAImpl{}
	})
	services.AddSingletonByFactory(core.TypeOf[crossGoroutineB](), func(provider core.IServiceProvider) any {
		enteredBOnce.Do(func() { close(enteredB) })
		<-enteredA
		provider.GetRequiredService(core.TypeOf[crossGoroutineA]())
		return &crossGoroutineBImpl{}
	})
	services.AddSingleton(core.TypeOf[*postCycleHealthyService](), core.TypeOf[*postCycleHealthyService]())
	provider := services.BuildServiceProvider()

	start := make(chan struct{})
	results := make(chan any, 2)
	resolve := func(serviceType core.Type) {
		<-start
		defer func() {
			results <- recover()
		}()
		provider.GetRequiredService(serviceType)
	}
	go resolve(core.TypeOf[crossGoroutineA]())
	go resolve(core.TypeOf[crossGoroutineB]())
	close(start)

	for i := 0; i < 2; i++ {
		select {
		case recovered := <-results:
			if recovered == nil {
				t.Fatal("cross-goroutine cycle resolved without an error")
			}
			if !strings.Contains(fmt.Sprint(recovered), "circular dependency") {
				t.Fatalf("unexpected cycle error: %v", recovered)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("cross-goroutine factory cycle did not fail fast")
		}
	}

	if GetRequiredService[*postCycleHealthyService](provider) == nil {
		t.Fatal("provider did not recover after rejecting the cycle")
	}
}

func TestScopedDisposalRunsOnceInReverseCreationOrder(t *testing.T) {
	log := &lifecycleLog{}
	services := newTestCollection()
	services.AddScopeByFactory(core.TypeOf[*scopedLifecycleDependency](), func(core.IServiceProvider) any {
		return &scopedLifecycleDependency{log: log}
	})
	services.AddScopeByFactory(core.TypeOf[*scopedLifecycleParent](), func(provider core.IServiceProvider) any {
		dependency := GetRequiredService[*scopedLifecycleDependency](provider)
		return &scopedLifecycleParent{dependency: dependency, log: log}
	})
	scope := services.BuildServiceProvider().CreateScope()
	if GetRequiredService[*scopedLifecycleParent](scope.ServiceProvider()) == nil {
		t.Fatal("parent service was not resolved")
	}

	disposeTestScope(t, scope)
	if got := log.String(); got != "parent,dependency" {
		t.Fatalf("disposal order = %q, want %q", got, "parent,dependency")
	}
	disposeTestScope(t, scope)
	if got := log.String(); got != "parent,dependency" {
		t.Fatalf("repeated close changed disposal order: %q", got)
	}
}

func TestTransientServicesAreDisposedWithResolvingScope(t *testing.T) {
	services := newTestCollection()
	services.AddTransientByFactory(core.TypeOf[*transientLifecycleProbe](), func(core.IServiceProvider) any {
		return &transientLifecycleProbe{}
	})
	scope := services.BuildServiceProvider().CreateScope()
	first := GetRequiredService[*transientLifecycleProbe](scope.ServiceProvider())
	second := GetRequiredService[*transientLifecycleProbe](scope.ServiceProvider())
	if first == second {
		t.Fatal("transient resolution reused an instance")
	}
	disposeTestScope(t, scope)
	if got := atomic.LoadInt32(&first.closed); got != 1 {
		t.Fatalf("first transient closed %d times, want 1", got)
	}
	if got := atomic.LoadInt32(&second.closed); got != 1 {
		t.Fatalf("second transient closed %d times, want 1", got)
	}
}

func TestProviderDisposesOwnedSingletonsButNotInjectedInstances(t *testing.T) {
	ownedServices := newTestCollection()
	ownedServices.AddSingletonByFactory(core.TypeOf[*singletonLifecycleProbe](), func(core.IServiceProvider) any {
		return &singletonLifecycleProbe{}
	})
	ownedProvider := ownedServices.BuildServiceProvider()
	owned := GetRequiredService[*singletonLifecycleProbe](ownedProvider)
	disposeTestProvider(t, ownedProvider)
	disposeTestProvider(t, ownedProvider)
	if got := atomic.LoadInt32(&owned.closed); got != 1 {
		t.Fatalf("owned singleton closed %d times, want 1", got)
	}

	injected := &singletonLifecycleProbe{}
	injectedServices := newTestCollection()
	injectedServices.AddsSingletonByInstance(core.TypeOf[*singletonLifecycleProbe](), injected)
	injectedProvider := injectedServices.BuildServiceProvider()
	if GetRequiredService[*singletonLifecycleProbe](injectedProvider) != injected {
		t.Fatal("injected instance was not returned")
	}
	disposeTestProvider(t, injectedProvider)
	if got := atomic.LoadInt32(&injected.closed); got != 0 {
		t.Fatalf("injected instance closed %d times, want 0", got)
	}
}

func TestClosedScopeRejectsNewResolution(t *testing.T) {
	services := newTestCollection()
	services.AddScopeByFactory(core.TypeOf[*transientLifecycleProbe](), func(core.IServiceProvider) any {
		return &transientLifecycleProbe{}
	})
	scope := services.BuildServiceProvider().CreateScope()
	disposeTestScope(t, scope)
	mustPanic(t, func() {
		scope.ServiceProvider().GetRequiredService(core.TypeOf[*transientLifecycleProbe]())
	})
}

func TestProviderKeepsRegistrationSnapshotAfterBuild(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	provider := services.BuildServiceProvider()

	services.Replace(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)
	if got := GetRequiredService[testMarker](provider).ID(); got != 1 {
		t.Fatalf("provider observed post-build registration mutation, id = %d", got)
	}
}

func TestDirectAndCollectionResolutionShareSingleton(t *testing.T) {
	for _, collectionFirst := range []bool{false, true} {
		name := "direct-first"
		if collectionFirst {
			name = "collection-first"
		}
		t.Run(name, func(t *testing.T) {
			services := newTestCollection()
			var calls int32
			services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
				atomic.AddInt32(&calls, 1)
				return &testMarkerA{id: 1}
			})
			provider := services.BuildServiceProvider()

			var direct testMarker
			var items []testMarker
			if collectionFirst {
				items = GetServices[testMarker](provider)
				direct = GetRequiredService[testMarker](provider)
			} else {
				direct = GetRequiredService[testMarker](provider)
				items = GetServices[testMarker](provider)
			}
			if len(items) != 1 {
				t.Fatalf("service count = %d, want 1", len(items))
			}
			if direct != items[0] {
				t.Fatal("direct resolution and service collection returned different singleton instances")
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("singleton factory calls = %d, want 1", got)
			}
		})
	}
}

func TestDirectAndCollectionResolutionShareMultipleRegistrations(t *testing.T) {
	services := newTestCollection()
	var calls [2]int32
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls[0], 1)
		return &testMarkerA{id: 1}
	})
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls[1], 1)
		return &testMarkerB{id: 2}
	})
	provider := services.BuildServiceProvider()

	direct := GetRequiredService[testMarker](provider)
	items := GetServices[testMarker](provider)
	if len(items) != 2 {
		t.Fatalf("service count = %d, want 2", len(items))
	}
	if direct != items[0] {
		t.Fatal("direct resolution did not reuse the first singleton registration")
	}
	if items[0] == items[1] {
		t.Fatal("multiple singleton registrations shared one instance")
	}
	if calls[0] != 1 || calls[1] != 1 {
		t.Fatalf("singleton factory calls = [%d %d], want [1 1]", calls[0], calls[1])
	}
}

func TestDirectAndCollectionResolutionShareScopedInstance(t *testing.T) {
	services := newTestCollection()
	var calls [2]int32
	services.AddScopeByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls[0], 1)
		return &testMarkerA{id: 1}
	})
	services.AddScopeByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls[1], 1)
		return &testMarkerB{id: 2}
	})
	provider := services.BuildServiceProvider()
	firstScope := provider.CreateScope().ServiceProvider()
	secondScope := provider.CreateScope().ServiceProvider()

	first := GetServices[testMarker](firstScope)
	direct := GetRequiredService[testMarker](firstScope)
	if len(first) != 2 {
		t.Fatalf("first scope service count = %d, want 2", len(first))
	}
	if direct != first[0] {
		t.Fatal("scoped direct resolution did not reuse the first registration in the same scope")
	}
	if first[0] == first[1] {
		t.Fatal("multiple scoped registrations shared one instance")
	}
	if calls[0] != 1 || calls[1] != 1 {
		t.Fatalf("first scope factory calls = [%d %d], want [1 1]", calls[0], calls[1])
	}

	second := GetServices[testMarker](secondScope)
	if len(second) != 2 {
		t.Fatalf("second scope service count = %d, want 2", len(second))
	}
	if first[0] == second[0] || first[1] == second[1] {
		t.Fatal("scoped registrations leaked across scopes")
	}
	if calls[0] != 2 || calls[1] != 2 {
		t.Fatalf("scoped factory calls = [%d %d], want [2 2]", calls[0], calls[1])
	}
}

func TestConcurrentDirectAndCollectionResolutionShareSingleton(t *testing.T) {
	services := newTestCollection()
	var calls int32
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls, 1)
		time.Sleep(2 * time.Millisecond)
		return &testMarkerA{id: 1}
	})
	provider := services.BuildServiceProvider()

	const workers = 64
	start := make(chan struct{})
	results := make([]testMarker, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start
			if index%2 == 0 {
				results[index] = GetRequiredService[testMarker](provider)
				return
			}
			items := GetServices[testMarker](provider)
			if len(items) != 1 {
				panic(fmt.Sprintf("worker %d resolved %d services, want 1", index, len(items)))
			}
			results[index] = items[0]
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("singleton factory calls = %d, want 1", got)
	}
	for i := range results {
		if results[i] != results[0] {
			t.Fatalf("worker %d received a different singleton instance", i)
		}
	}
}

func TestDirectAndCollectionResolutionDisposeSingletonOnce(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[*singletonLifecycleProbe](), func(core.IServiceProvider) any {
		return &singletonLifecycleProbe{}
	})
	provider := services.BuildServiceProvider()

	direct := GetRequiredService[*singletonLifecycleProbe](provider)
	items := GetServices[*singletonLifecycleProbe](provider)
	if len(items) != 1 || direct != items[0] {
		t.Fatal("direct resolution and service collection did not share the disposable singleton")
	}
	disposeTestProvider(t, provider)
	if got := atomic.LoadInt32(&direct.closed); got != 1 {
		t.Fatalf("singleton closed %d times, want 1", got)
	}
}

func TestSecondRegistrationCanDependOnDirectResolution(t *testing.T) {
	for _, collectionFirst := range []bool{false, true} {
		name := "direct-first"
		if collectionFirst {
			name = "collection-first"
		}
		t.Run(name, func(t *testing.T) {
			services := newTestCollection()
			services.AddSingleton(core.TypeOf[directCollectionHandler](), core.TypeOf[*directCollectionHandlerOne]())
			services.AddSingleton(core.TypeOf[directCollectionHandler](), core.TypeOf[*directCollectionHandlerTwo]())
			provider := services.BuildServiceProvider()

			var direct directCollectionHandler
			var items []directCollectionHandler
			if collectionFirst {
				items = GetServices[directCollectionHandler](provider)
				direct = GetRequiredService[directCollectionHandler](provider)
			} else {
				direct = GetRequiredService[directCollectionHandler](provider)
				items = GetServices[directCollectionHandler](provider)
			}
			if len(items) != 2 {
				t.Fatalf("handler count = %d, want 2", len(items))
			}
			second, ok := items[1].(*directCollectionHandlerTwo)
			if !ok {
				t.Fatalf("second handler type = %T", items[1])
			}
			if direct != items[0] {
				t.Fatal("direct resolution did not reuse the first handler registration")
			}
			if second.dependency != items[0] {
				t.Fatal("second registration did not depend on the canonical first registration")
			}
		})
	}
}

func TestRegisteredCircularDependenciesStillFailFast(t *testing.T) {
	services := newTestCollection()
	services.AddTransient(core.TypeOf[*testCycleA](), core.TypeOf[*testCycleA]())
	services.AddTransient(core.TypeOf[*testCycleB](), core.TypeOf[*testCycleB]())
	provider := services.BuildServiceProvider()

	mustPanic(t, func() {
		GetRequiredService[*testCycleA](provider)
	})
}

func disposeTestScope(t *testing.T, scope core.IServiceScope) {
	t.Helper()
	disposable, ok := scope.(core.IDisposable)
	if !ok {
		t.Fatal("service scope does not implement core.IDisposable")
	}
	disposable.Dispose()
}

func disposeTestProvider(t *testing.T, provider core.IServiceProvider) {
	t.Helper()
	disposable, ok := provider.(core.IDisposable)
	if !ok {
		t.Fatal("service provider does not implement core.IDisposable")
	}
	disposable.Dispose()
}
