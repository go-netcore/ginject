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

type dynamicMarker interface {
	DynamicID() int
}

type dynamicMarkerA struct {
	id int
}

func (*dynamicMarkerA) Ctor() {}

func (t *dynamicMarkerA) DynamicID() int { return t.id }

type dynamicDependency struct {
	label string
}

func (*dynamicDependency) Ctor() {}

func (t *dynamicDependency) Label() string { return t.label }

type dynamicFactoryService struct {
	value string
}

func (t *dynamicFactoryService) Value() string { return t.value }

type dynamicConstructorService struct {
	dependency *dynamicDependency
	factory    *dynamicFactoryService
}

func (*dynamicConstructorService) Ctor() {}

func (t *dynamicConstructorService) Ctor_(
	dependency *dynamicDependency,
	factory *dynamicFactoryService,
) {
	t.dependency = dependency
	t.factory = factory
}

type dynamicSliceElement interface {
	SliceID() int
}

type dynamicSliceElementA struct {
	id int
}

func (*dynamicSliceElementA) Ctor() {}

func (t *dynamicSliceElementA) SliceID() int { return t.id }

type dynamicSliceElementB struct {
	id int
}

func (*dynamicSliceElementB) Ctor() {}

func (t *dynamicSliceElementB) SliceID() int { return t.id }

type dynamicSliceConsumer struct {
	elements []dynamicSliceElement
}

func (*dynamicSliceConsumer) Ctor() {}

func (t *dynamicSliceConsumer) Ctor_(elements []dynamicSliceElement) {
	t.elements = elements
}

type dynamicScopedService struct {
	id int32
}

func (*dynamicScopedService) Ctor() {}

type dynamicSingletonScopedConsumer struct {
	scoped *dynamicScopedService
}

func (*dynamicSingletonScopedConsumer) Ctor() {}

func (t *dynamicSingletonScopedConsumer) Ctor_(scoped *dynamicScopedService) {
	t.scoped = scoped
}

type dynamicTransientService struct {
	id int32
}

func (*dynamicTransientService) Ctor() {}

type dynamicNoConstructorValue struct {
	value int
}

type dynamicNoConstructorPointer struct {
	value int
}

type dynamicLayeredConstructor struct {
	dependency    *dynamicDependency
	defaultCalls  int32
	injectedCalls int32
}

func (t *dynamicLayeredConstructor) Ctor() {
	atomic.AddInt32(&t.defaultCalls, 1)
}

func (t *dynamicLayeredConstructor) Ctor_(dependency *dynamicDependency) {
	atomic.AddInt32(&t.injectedCalls, 1)
	t.dependency = dependency
}

type dynamicCreated struct {
	dependency *dynamicDependency
	name       string
	age        int
}

func (*dynamicCreated) Ctor() {}

func (t *dynamicCreated) Ctor_(dependency *dynamicDependency, name string, age int) {
	t.dependency = dependency
	t.name = name
	t.age = age
}

type dynamicDisposalLog struct {
	mutex sync.Mutex
	order []string
}

func (t *dynamicDisposalLog) add(value string) {
	t.mutex.Lock()
	t.order = append(t.order, value)
	t.mutex.Unlock()
}

func (t *dynamicDisposalLog) String() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return strings.Join(t.order, ",")
}

type dynamicScopeDependency struct {
	log *dynamicDisposalLog
}

func (t *dynamicScopeDependency) Dispose() {
	t.log.add("dependency")
}

type dynamicScopeParent struct {
	dependency *dynamicScopeDependency
	log        *dynamicDisposalLog
}

func (t *dynamicScopeParent) Dispose() {
	t.log.add("parent")
}

type dynamicSingletonDisposable struct {
	disposed int32
}

func (t *dynamicSingletonDisposable) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}

type dynamicTransientDisposable struct {
	disposed int32
}

func (t *dynamicTransientDisposable) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}

type dynamicInstanceDisposable struct {
	disposed int32
}

func (t *dynamicInstanceDisposable) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}

type dynamicConcurrentSingleton struct {
	id int
}

type dynamicConcurrentScoped struct {
	id int
}

type dynamicCycleA struct{}

type dynamicCycleB struct{}

type dynamicConstructorCycleA struct{}

type dynamicConstructorCycleB struct{}

func (*dynamicConstructorCycleA) Ctor_(dependency *dynamicConstructorCycleB) {}

func (*dynamicConstructorCycleB) Ctor_(dependency *dynamicConstructorCycleA) {}

type dynamicHealthyService struct{}

func (*dynamicHealthyService) Ctor() {}

func TestDynamicEngineResolvesNodesAndLifetimes(t *testing.T) {
	services := newTestCollection()
	instance := &dynamicMarkerA{id: 11}
	services.AddsSingletonByInstance(core.TypeOf[dynamicMarker](), instance)
	services.AddSingletonByFactory(core.TypeOf[*dynamicDependency](), func(core.IServiceProvider) any {
		return &dynamicDependency{label: "dep"}
	})
	services.AddSingletonByFactory(core.TypeOf[*dynamicFactoryService](), func(core.IServiceProvider) any {
		return &dynamicFactoryService{value: "factory"}
	})
	services.AddSingleton(core.TypeOf[*dynamicConstructorService](), core.TypeOf[*dynamicConstructorService]())
	services.AddSingletonByFactory(core.TypeOf[dynamicSliceElement](), func(core.IServiceProvider) any {
		return &dynamicSliceElementA{id: 1}
	})
	services.AddSingletonByFactory(core.TypeOf[dynamicSliceElement](), func(core.IServiceProvider) any {
		return &dynamicSliceElementB{id: 2}
	})
	services.AddSingleton(core.TypeOf[*dynamicSliceConsumer](), core.TypeOf[*dynamicSliceConsumer]())
	var scopedCalls int32
	services.AddScopeByFactory(core.TypeOf[*dynamicScopedService](), func(core.IServiceProvider) any {
		return &dynamicScopedService{id: atomic.AddInt32(&scopedCalls, 1)}
	})
	var transientCalls int32
	services.AddTransientByFactory(core.TypeOf[*dynamicTransientService](), func(core.IServiceProvider) any {
		return &dynamicTransientService{id: atomic.AddInt32(&transientCalls, 1)}
	})
	services.AddTransient(core.TypeOf[dynamicNoConstructorValue](), core.TypeOf[dynamicNoConstructorValue]())
	services.AddTransient(core.TypeOf[*dynamicNoConstructorPointer](), core.TypeOf[*dynamicNoConstructorPointer]())
	services.AddTransient(core.TypeOf[*dynamicLayeredConstructor](), core.TypeOf[*dynamicLayeredConstructor]())

	provider := services.BuildServiceProvider()
	defer disposeTestProvider(t, provider)

	if got := GetRequiredService[dynamicMarker](provider); got != instance {
		t.Fatal("instance registration did not return the registered instance")
	}

	dependency := GetRequiredService[*dynamicDependency](provider)
	factoryService := GetRequiredService[*dynamicFactoryService](provider)
	constructorService := GetRequiredService[*dynamicConstructorService](provider)
	if constructorService.dependency != dependency || constructorService.factory != factoryService {
		t.Fatal("constructor dependencies were not resolved by the compiled dynamic")
	}

	serviceProvider := GetRequiredService[core.IServiceProvider](provider)
	if serviceProvider == nil || GetRequiredService[*dynamicDependency](serviceProvider) != dependency {
		t.Fatal("built-in IServiceProvider node did not expose the current provider")
	}
	scopeFactory := GetRequiredService[core.IServiceScopeFactory](provider)
	if scopeFactory == nil {
		t.Fatal("built-in IServiceScopeFactory node was not resolved")
	}
	builtScope := scopeFactory.CreateScope()
	if builtScope == nil || builtScope.ServiceProvider() == nil {
		t.Fatal("built-in IServiceScopeFactory did not create a usable scope")
	}
	disposeTestScope(t, builtScope)

	direct := GetRequiredService[dynamicSliceElement](provider)
	items := GetServices[dynamicSliceElement](provider)
	if len(items) != 2 {
		t.Fatalf("service collection count = %d, want 2", len(items))
	}
	typedItems, ok := provider.GetService(core.TypeOf[[]dynamicSliceElement]()).([]dynamicSliceElement)
	if !ok || len(typedItems) != 2 || typedItems[0] != items[0] || typedItems[1] != items[1] {
		t.Fatalf("service collection did not return a typed slice: %T %v", typedItems, typedItems)
	}
	if direct != items[0] || items[0].SliceID() != 1 || items[1].SliceID() != 2 {
		t.Fatalf("service collection order or shared singleton is incorrect: direct=%v items=%v", direct, items)
	}
	consumer := GetRequiredService[*dynamicSliceConsumer](provider)
	if len(consumer.elements) != 2 || consumer.elements[0] != items[0] || consumer.elements[1] != items[1] {
		t.Fatal("slice constructor dependency did not reuse the canonical registrations")
	}

	if got := GetRequiredService[dynamicNoConstructorValue](provider); got.value != 0 {
		t.Fatalf("value service without constructor = %#v", got)
	}
	if got := GetRequiredService[*dynamicNoConstructorPointer](provider); got == nil || got.value != 0 {
		t.Fatalf("pointer service without constructor = %#v", got)
	}

	layered := GetRequiredService[*dynamicLayeredConstructor](provider)
	if layered == nil || layered.dependency != dependency {
		t.Fatal("layered constructor did not receive its dependency")
	}
	if atomic.LoadInt32(&layered.injectedCalls) != 1 || atomic.LoadInt32(&layered.defaultCalls) != 0 {
		t.Fatalf(
			"constructor calls = injected:%d default:%d, want injected:1 default:0",
			atomic.LoadInt32(&layered.injectedCalls),
			atomic.LoadInt32(&layered.defaultCalls),
		)
	}

	firstScope := provider.CreateScope()
	secondScope := provider.CreateScope()
	defer disposeTestScope(t, firstScope)
	defer disposeTestScope(t, secondScope)
	firstScopeProvider := firstScope.ServiceProvider()
	if GetRequiredService[core.IServiceProvider](firstScopeProvider) != firstScopeProvider {
		t.Fatal("built-in IServiceProvider did not retain the current scope")
	}
	first := GetRequiredService[*dynamicScopedService](firstScope.ServiceProvider())
	again := GetRequiredService[*dynamicScopedService](firstScope.ServiceProvider())
	second := GetRequiredService[*dynamicScopedService](secondScope.ServiceProvider())
	if first != again {
		t.Fatal("scoped service was not shared within one scope")
	}
	if first == second {
		t.Fatal("scoped service leaked across scopes")
	}
	scopedItems := GetServices[*dynamicScopedService](firstScope.ServiceProvider())
	if len(scopedItems) != 1 || scopedItems[0] != first {
		t.Fatal("scoped direct and collection resolution did not share one instance")
	}

	transientOne := GetRequiredService[*dynamicTransientService](firstScope.ServiceProvider())
	transientTwo := GetRequiredService[*dynamicTransientService](firstScope.ServiceProvider())
	if transientOne == transientTwo || transientOne.id == transientTwo.id {
		t.Fatal("transient service reused an instance")
	}

	mustPanic(t, func() {
		GetRequiredService[*dynamicScopedService](provider)
	})

	created := CreateInstance[*dynamicCreated](provider, "john", 36)
	if created.dependency != dependency || created.name != "john" || created.age != 36 {
		t.Fatalf("CreateInstance result = %#v", created)
	}
}

func TestDynamicEngineDisposalAndOwnership(t *testing.T) {
	log := &dynamicDisposalLog{}
	services := newTestCollection()
	services.AddScopeByFactory(core.TypeOf[*dynamicScopeDependency](), func(core.IServiceProvider) any {
		return &dynamicScopeDependency{log: log}
	})
	services.AddScopeByFactory(core.TypeOf[*dynamicScopeParent](), func(provider core.IServiceProvider) any {
		dependency := GetRequiredService[*dynamicScopeDependency](provider)
		return &dynamicScopeParent{dependency: dependency, log: log}
	})
	services.AddSingletonByFactory(core.TypeOf[*dynamicSingletonDisposable](), func(core.IServiceProvider) any {
		return &dynamicSingletonDisposable{}
	})
	services.AddTransientByFactory(core.TypeOf[*dynamicTransientDisposable](), func(core.IServiceProvider) any {
		return &dynamicTransientDisposable{}
	})
	injected := &dynamicInstanceDisposable{}
	services.AddsSingletonByInstance(core.TypeOf[*dynamicInstanceDisposable](), injected)

	provider := services.BuildServiceProvider()
	singletonFromRoot := GetRequiredService[*dynamicSingletonDisposable](provider)
	scope := provider.CreateScope()
	parent := GetRequiredService[*dynamicScopeParent](scope.ServiceProvider())
	singletonFromScope := GetRequiredService[*dynamicSingletonDisposable](scope.ServiceProvider())
	if parent.dependency == nil || singletonFromRoot != singletonFromScope {
		t.Fatal("scope or singleton resolution did not preserve ownership")
	}

	transientOne := GetRequiredService[*dynamicTransientDisposable](scope.ServiceProvider())
	transientTwo := GetRequiredService[*dynamicTransientDisposable](scope.ServiceProvider())
	disposeTestScope(t, scope)
	if got := log.String(); got != "parent,dependency" {
		t.Fatalf("scope disposal order = %q, want %q", got, "parent,dependency")
	}
	if atomic.LoadInt32(&transientOne.disposed) != 1 || atomic.LoadInt32(&transientTwo.disposed) != 1 {
		t.Fatal("transient services were not disposed exactly once by their scope")
	}

	rootTransient := GetRequiredService[*dynamicTransientDisposable](provider)
	if GetRequiredService[*dynamicInstanceDisposable](provider) != injected {
		t.Fatal("injected instance was not returned")
	}
	disposeTestProvider(t, provider)
	disposeTestProvider(t, provider)
	if atomic.LoadInt32(&singletonFromRoot.disposed) != 1 {
		t.Fatal("singleton was not disposed exactly once by the provider")
	}
	if atomic.LoadInt32(&rootTransient.disposed) != 1 {
		t.Fatal("root transient was not disposed exactly once by the provider")
	}
	if atomic.LoadInt32(&injected.disposed) != 0 {
		t.Fatal("externally injected instance was disposed by the container")
	}
}

func TestDynamicEngineConcurrentConstruction(t *testing.T) {
	services := newTestCollection()
	var singletonCalls int32
	var scopedCalls int32
	services.AddSingletonByFactory(core.TypeOf[*dynamicConcurrentSingleton](), func(core.IServiceProvider) any {
		atomic.AddInt32(&singletonCalls, 1)
		time.Sleep(2 * time.Millisecond)
		return &dynamicConcurrentSingleton{id: 1}
	})
	services.AddScopeByFactory(core.TypeOf[*dynamicConcurrentScoped](), func(core.IServiceProvider) any {
		atomic.AddInt32(&scopedCalls, 1)
		time.Sleep(2 * time.Millisecond)
		return &dynamicConcurrentScoped{id: 1}
	})

	provider := services.BuildServiceProvider()
	defer disposeTestProvider(t, provider)

	const workers = 64
	start := make(chan struct{})
	singletonResults := make([]*dynamicConcurrentSingleton, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start
			if index%2 == 0 {
				singletonResults[index] = GetRequiredService[*dynamicConcurrentSingleton](provider)
				return
			}
			items := GetServices[*dynamicConcurrentSingleton](provider)
			if len(items) != 1 {
				t.Errorf("collection resolution count = %d, want 1", len(items))
				return
			}
			singletonResults[index] = items[0]
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&singletonCalls); got != 1 {
		t.Fatalf("singleton factory calls = %d, want 1", got)
	}
	for i := range singletonResults {
		if singletonResults[i] == nil || singletonResults[i] != singletonResults[0] {
			t.Fatalf("worker %d received a different singleton", i)
		}
	}

	scope := provider.CreateScope()
	defer disposeTestScope(t, scope)
	start = make(chan struct{})
	scopedResults := make([]*dynamicConcurrentScoped, workers)
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start
			scopedResults[index] = GetRequiredService[*dynamicConcurrentScoped](scope.ServiceProvider())
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&scopedCalls); got != 1 {
		t.Fatalf("scoped factory calls = %d, want 1", got)
	}
	for i := range scopedResults {
		if scopedResults[i] == nil || scopedResults[i] != scopedResults[0] {
			t.Fatalf("worker %d received a different scoped instance", i)
		}
	}
}

func TestDynamicEngineDetectsCircularDependencies(t *testing.T) {
	services := newTestCollection()
	services.AddTransientByFactory(core.TypeOf[*dynamicCycleA](), func(provider core.IServiceProvider) any {
		provider.GetRequiredService(core.TypeOf[*dynamicCycleB]())
		return &dynamicCycleA{}
	})
	services.AddTransientByFactory(core.TypeOf[*dynamicCycleB](), func(provider core.IServiceProvider) any {
		provider.GetRequiredService(core.TypeOf[*dynamicCycleA]())
		return &dynamicCycleB{}
	})
	services.AddSingleton(core.TypeOf[*dynamicHealthyService](), core.TypeOf[*dynamicHealthyService]())

	provider := services.BuildServiceProvider()
	defer disposeTestProvider(t, provider)
	mustPanicContaining(t, "circular dependency", func() {
		GetRequiredService[*dynamicCycleA](provider)
	})
	if GetRequiredService[*dynamicHealthyService](provider) == nil {
		t.Fatal("provider did not recover after rejecting a circular dependency")
	}

	constructorServices := newTestCollection()
	constructorServices.AddTransient(core.TypeOf[*dynamicConstructorCycleA](), core.TypeOf[*dynamicConstructorCycleA]())
	constructorServices.AddTransient(core.TypeOf[*dynamicConstructorCycleB](), core.TypeOf[*dynamicConstructorCycleB]())
	constructorProvider := constructorServices.BuildServiceProvider()
	defer disposeTestProvider(t, constructorProvider)
	mustPanicContaining(t, "circular dependency", func() {
		GetRequiredService[*dynamicConstructorCycleA](constructorProvider)
	})
}

func TestDynamicEngineCrossGoroutineFactoryCycleFailsFast(t *testing.T) {
	services := newTestCollection()
	enteredA := make(chan struct{})
	enteredB := make(chan struct{})
	var enteredAOnce sync.Once
	var enteredBOnce sync.Once
	services.AddSingletonByFactory(core.TypeOf[*dynamicCycleA](), func(provider core.IServiceProvider) any {
		enteredAOnce.Do(func() { close(enteredA) })
		<-enteredB
		provider.GetRequiredService(core.TypeOf[*dynamicCycleB]())
		return &dynamicCycleA{}
	})
	services.AddSingletonByFactory(core.TypeOf[*dynamicCycleB](), func(provider core.IServiceProvider) any {
		enteredBOnce.Do(func() { close(enteredB) })
		<-enteredA
		provider.GetRequiredService(core.TypeOf[*dynamicCycleA]())
		return &dynamicCycleB{}
	})
	services.AddSingleton(core.TypeOf[*dynamicHealthyService](), core.TypeOf[*dynamicHealthyService]())

	provider := services.BuildServiceProvider()
	defer disposeTestProvider(t, provider)
	start := make(chan struct{})
	results := make(chan any, 2)
	resolve := func(serviceType core.Type) {
		<-start
		defer func() {
			results <- recover()
		}()
		provider.GetRequiredService(serviceType)
	}
	go resolve(core.TypeOf[*dynamicCycleA]())
	go resolve(core.TypeOf[*dynamicCycleB]())
	close(start)

	for i := 0; i < 2; i++ {
		select {
		case recovered := <-results:
			if recovered == nil {
				t.Fatal("cross-goroutine factory cycle resolved without an error")
			}
			if !strings.Contains(fmt.Sprint(recovered), "circular dependency") {
				t.Fatalf("unexpected cycle error: %v", recovered)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("cross-goroutine factory cycle did not fail fast")
		}
	}
	if GetRequiredService[*dynamicHealthyService](provider) == nil {
		t.Fatal("provider did not recover after cross-goroutine cycle rejection")
	}
}

func TestDynamicEngineRejectsClosedProviderAndScope(t *testing.T) {
	services := newTestCollection()
	services.AddScopeByFactory(core.TypeOf[*dynamicScopedService](), func(core.IServiceProvider) any {
		return &dynamicScopedService{}
	})
	services.AddSingleton(core.TypeOf[*dynamicSingletonScopedConsumer](), core.TypeOf[*dynamicSingletonScopedConsumer]())
	provider := services.BuildServiceProvider()

	mustPanicContaining(t, "cannot resolve scope service", func() {
		GetRequiredService[*dynamicScopedService](provider)
	})
	mustPanicContaining(t, "cannot consume scope service", func() {
		GetRequiredService[*dynamicSingletonScopedConsumer](provider)
	})

	scope := provider.CreateScope()
	if GetRequiredService[*dynamicScopedService](scope.ServiceProvider()) == nil {
		t.Fatal("scoped service was not resolved")
	}
	disposeTestScope(t, scope)
	mustPanicContaining(t, "service provider is closed", func() {
		scope.ServiceProvider().GetRequiredService(core.TypeOf[*dynamicScopedService]())
	})

	disposeTestProvider(t, provider)
	mustPanicContaining(t, "service provider is closed", func() {
		provider.GetRequiredService(core.TypeOf[*dynamicScopedService]())
	})
}
