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

type testMarker interface {
	ID() int
}

type testMarkerA struct {
	id int
}

func (*testMarkerA) Ctor() {}

func (t *testMarkerA) ID() int { return t.id }

type testMarkerB struct {
	id int
}

func (t *testMarkerB) Ctor() { t.id = 2 }

func (t *testMarkerB) ID() int { return t.id }

type testDependency interface {
	Value() string
}

type testDep struct {
	value string
}

func (*testDep) Ctor() {}

func (t *testDep) Value() string { return t.value }

type testConsumer struct {
	dependency testDependency
}

func (*testConsumer) Ctor() {}

func (t *testConsumer) Ctor_(dependency testDependency) {
	t.dependency = dependency
}

func (t *testConsumer) Value() string { return t.dependency.Value() }

type testScoped struct {
	id int32
}

func (*testScoped) Ctor() {}

type testSiblingSingleton struct{}

func (*testSiblingSingleton) Ctor() {}

type testSiblingScoped struct{}

func (*testSiblingScoped) Ctor() {}

type testSiblingConsumer struct {
	singleton *testSiblingSingleton
	scoped    *testSiblingScoped
}

func (*testSiblingConsumer) Ctor() {}

func (t *testSiblingConsumer) Ctor_(singleton *testSiblingSingleton, scoped *testSiblingScoped) {
	t.singleton = singleton
	t.scoped = scoped
}

type testTransient struct {
	id int32
}

func (*testTransient) Ctor() {}

type testProviderCapture struct {
	provider core.IServiceProvider
}

func (*testProviderCapture) Ctor() {}

var testSharedDependencyCalls int32

type testSharedDependency struct{}

func (*testSharedDependency) Ctor() {
	atomic.AddInt32(&testSharedDependencyCalls, 1)
}

type testSharedConsumer struct {
	dependency *testSharedDependency
}

var testSharedConsumerDefaultCalls int32
var testSharedConsumerInjectedCalls int32

func (*testSharedConsumer) Ctor() {
	atomic.AddInt32(&testSharedConsumerDefaultCalls, 1)
}

func (t *testSharedConsumer) Ctor_(dependency *testSharedDependency) {
	atomic.AddInt32(&testSharedConsumerInjectedCalls, 1)
	t.dependency = dependency
}

type testLayeredConstructor struct {
	dependency    *testSharedDependency
	defaultCalls  int32
	injectedCalls int32
}

func (t *testLayeredConstructor) Ctor() {
	atomic.AddInt32(&t.defaultCalls, 1)
}

func (t *testLayeredConstructor) Ctor_(dependency *testSharedDependency) {
	atomic.AddInt32(&t.injectedCalls, 1)
	t.dependency = dependency
}

type testOther interface {
	Other() int
}

type testOtherImpl struct{}

func (*testOtherImpl) Ctor() {}

func (*testOtherImpl) Other() int { return 42 }

type testConsumerScoped struct {
	dependency *testScoped
}

func (*testConsumerScoped) Ctor() {}

func (t *testConsumerScoped) Ctor_(dependency *testScoped) {
	t.dependency = dependency
}

type testCreated struct {
	dependency testDependency
	name       string
	age        int
}

func (*testCreated) Ctor() {}

func (t *testCreated) Ctor_(dependency testDependency, name string, age int) {
	t.dependency = dependency
	t.name = name
	t.age = age
}

type testPair struct {
	dependency testDependency
	first      string
	second     string
}

func (*testPair) Ctor() {}

func (t *testPair) Ctor_(dependency testDependency, first, second string) {
	t.dependency = dependency
	t.first = first
	t.second = second
}

type testMissing interface {
	Missing() int
}

type testNeedsMissing struct{}

func (*testNeedsMissing) Ctor_(dependency testMissing) {}

type testCycleA struct{}

func (*testCycleA) Ctor() {}

func (*testCycleA) Ctor_(dependency *testCycleB) {}

type testCycleB struct{}

func (*testCycleB) Ctor() {}

func (*testCycleB) Ctor_(dependency *testCycleA) {}

type testSelfSingleton struct{}

type testSelfTransient struct{}

func newTestCollection() *ServiceCollection {
	collection := &ServiceCollection{}
	collection.Ctor()
	return collection
}

func mustPanic(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}

func mustPanicContaining(t *testing.T, contains string, action func()) {
	t.Helper()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("expected panic containing %q", contains)
		}
		message := fmt.Sprint(recovered)
		if !strings.Contains(message, contains) {
			t.Fatalf("panic message %q does not contain %q", message, contains)
		}
	}()
	action()
}

func TestReservedContainerServiceTypesCannotBeRegistered(t *testing.T) {
	cases := []struct {
		name        string
		serviceType core.Type
	}{
		{name: "IServiceProvider", serviceType: core.TypeOf[core.IServiceProvider]()},
		{name: "IServiceScopeFactory", serviceType: core.TypeOf[core.IServiceScopeFactory]()},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			services := newTestCollection()
			services.AddSingletonByFactory(testCase.serviceType, func(core.IServiceProvider) any { return nil })
			mustPanicContaining(t, "reserved by the container", func() {
				services.BuildServiceProvider()
			})
		})
	}

	provider := newTestCollection().BuildServiceProvider()
	if GetRequiredService[core.IServiceProvider](provider) == nil {
		t.Fatal("built-in IServiceProvider was not resolved")
	}
	if GetRequiredService[core.IServiceScopeFactory](provider) == nil {
		t.Fatal("built-in IServiceScopeFactory was not resolved")
	}
}

func TestSingletonLifecycleAndInstanceRegistration(t *testing.T) {
	services := newTestCollection()
	instance := &testMarkerA{id: 7}
	services.AddsSingletonByInstance(core.TypeOf[testMarker](), instance)
	provider := services.BuildServiceProvider()

	first := GetRequiredService[testMarker](provider)
	second := GetRequiredService[testMarker](provider)
	scoped := GetRequiredService[testMarker](provider.CreateScope().ServiceProvider())
	if first != instance || second != instance || scoped != instance {
		t.Fatal("singleton by instance must return the registered instance everywhere")
	}
}

func TestScopeLifecycleAndScopeResolution(t *testing.T) {
	services := newTestCollection()
	services.AddScope(core.TypeOf[*testScoped](), core.TypeOf[*testScoped]())
	provider := services.BuildServiceProvider()

	firstScope := provider.CreateScope().ServiceProvider()
	secondScope := provider.CreateScope().ServiceProvider()
	first := GetRequiredService[*testScoped](firstScope)
	again := GetRequiredService[*testScoped](firstScope)
	direct := firstScope.GetRequiredService(core.TypeOf[*testScoped]())
	other := GetRequiredService[*testScoped](secondScope)

	if first != again || first != direct {
		t.Fatal("scoped service must be identical within one scope")
	}
	if first == other {
		t.Fatal("scoped service must differ across scopes")
	}
}

func TestRootProviderCannotResolveScopedService(t *testing.T) {
	services := newTestCollection()
	services.AddScope(core.TypeOf[*testScoped](), core.TypeOf[*testScoped]())
	provider := services.BuildServiceProvider()

	mustPanic(t, func() {
		GetRequiredService[*testScoped](provider)
	})
}

func TestScopedServiceCanConsumeSingletonAndScopedSiblings(t *testing.T) {
	services := newTestCollection()
	services.AddSingleton(core.TypeOf[*testSiblingSingleton](), core.TypeOf[*testSiblingSingleton]())
	services.AddScope(core.TypeOf[*testSiblingScoped](), core.TypeOf[*testSiblingScoped]())
	services.AddScope(core.TypeOf[*testSiblingConsumer](), core.TypeOf[*testSiblingConsumer]())
	provider := services.BuildServiceProvider()

	mustPanic(t, func() {
		GetRequiredService[*testSiblingConsumer](provider)
	})
	scope := provider.CreateScope()
	consumer := GetRequiredService[*testSiblingConsumer](scope.ServiceProvider())
	if consumer.singleton == nil || consumer.scoped == nil {
		t.Fatal("scoped consumer did not receive both sibling dependencies")
	}
}

func TestTransientLifecycle(t *testing.T) {
	services := newTestCollection()
	var calls int32
	services.AddTransientByFactory(core.TypeOf[*testTransient](), func(core.IServiceProvider) any {
		return &testTransient{id: atomic.AddInt32(&calls, 1)}
	})
	provider := services.BuildServiceProvider()

	first := GetRequiredService[*testTransient](provider)
	second := GetRequiredService[*testTransient](provider)
	if first == second {
		t.Fatal("transient service must produce a new instance per resolution")
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("transient factory calls = %d, want 2", got)
	}
}

func TestSingletonConstructionIsExactlyOnceUnderConcurrency(t *testing.T) {
	services := newTestCollection()
	var calls int32
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls, 1)
		time.Sleep(5 * time.Millisecond)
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
			results[index] = GetRequiredService[testMarker](provider)
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("singleton factory calls = %d, want 1", got)
	}
	for i, result := range results {
		if result != results[0] {
			t.Fatalf("workers received different singleton instances at index %d", i)
		}
	}
}

func TestScopedConstructionIsExactlyOnceWithinScope(t *testing.T) {
	services := newTestCollection()
	var calls int32
	services.AddScopeByFactory(core.TypeOf[*testScoped](), func(core.IServiceProvider) any {
		atomic.AddInt32(&calls, 1)
		time.Sleep(5 * time.Millisecond)
		return &testScoped{}
	})
	scope := services.BuildServiceProvider().CreateScope().ServiceProvider()

	const workers = 32
	start := make(chan struct{})
	results := make([]*testScoped, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start
			results[index] = GetRequiredService[*testScoped](scope)
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("scoped factory calls = %d, want 1", got)
	}
	for i, result := range results {
		if result != results[0] {
			t.Fatalf("workers received different scoped instances at index %d", i)
		}
	}
}

func TestConcurrentDependencyGraphUsesOneNodeCacheEntry(t *testing.T) {
	atomic.StoreInt32(&testSharedDependencyCalls, 0)
	atomic.StoreInt32(&testSharedConsumerDefaultCalls, 0)
	atomic.StoreInt32(&testSharedConsumerInjectedCalls, 0)
	services := newTestCollection()
	services.AddSingleton(core.TypeOf[*testSharedDependency](), core.TypeOf[*testSharedDependency]())
	services.AddSingleton(core.TypeOf[*testSharedConsumer](), core.TypeOf[*testSharedConsumer]())
	provider := services.BuildServiceProvider()

	const workers = 64
	start := make(chan struct{})
	consumers := make([]*testSharedConsumer, workers)
	var wait sync.WaitGroup
	wait.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start
			consumers[index] = GetRequiredService[*testSharedConsumer](provider)
			_ = GetRequiredService[*testSharedDependency](provider)
		}(i)
	}
	close(start)
	wait.Wait()

	if got := atomic.LoadInt32(&testSharedDependencyCalls); got != 1 {
		t.Fatalf("shared dependency constructed %d times, want 1", got)
	}
	if got := atomic.LoadInt32(&testSharedConsumerDefaultCalls); got != 0 {
		t.Fatalf("default constructor called %d times, want 0", got)
	}
	if got := atomic.LoadInt32(&testSharedConsumerInjectedCalls); got != 1 {
		t.Fatalf("injected constructor called %d times, want 1", got)
	}
	for i, consumer := range consumers {
		if consumer.dependency != consumers[0].dependency {
			t.Fatalf("consumer %d captured a different dependency instance", i)
		}
	}
	direct := GetRequiredService[*testSharedDependency](provider)
	if direct != consumers[0].dependency {
		t.Fatal("direct resolution and constructor injection used different singleton instances")
	}
}

func TestOnlySelectedConstructorRuns(t *testing.T) {
	services := newTestCollection()
	services.AddSingleton(core.TypeOf[*testSharedDependency](), core.TypeOf[*testSharedDependency]())
	services.AddSingleton(core.TypeOf[*testLayeredConstructor](), core.TypeOf[*testLayeredConstructor]())
	provider := services.BuildServiceProvider()

	assertSelectedOnly := func(instance *testLayeredConstructor) {
		t.Helper()
		if instance.dependency == nil {
			t.Fatal("injected constructor did not run")
		}
		if got := atomic.LoadInt32(&instance.defaultCalls); got != 0 {
			t.Fatalf("default constructor called %d times, want 0", got)
		}
		if got := atomic.LoadInt32(&instance.injectedCalls); got != 1 {
			t.Fatalf("injected constructor called %d times, want 1", got)
		}
	}

	assertSelectedOnly(GetRequiredService[*testLayeredConstructor](provider))
	assertSelectedOnly(CreateInstance[*testLayeredConstructor](provider))
}

func TestSingletonFactoryUsesRootProvider(t *testing.T) {
	services := newTestCollection()
	services.AddScope(core.TypeOf[*testScoped](), core.TypeOf[*testScoped]())
	services.AddSingletonByFactory(core.TypeOf[*testProviderCapture](), func(provider core.IServiceProvider) any {
		return &testProviderCapture{provider: provider}
	})
	provider := services.BuildServiceProvider()
	scope := provider.CreateScope().ServiceProvider()

	captured := GetRequiredService[*testProviderCapture](scope)
	mustPanic(t, func() {
		captured.provider.GetService(core.TypeOf[*testScoped]())
	})
}

func TestMissingServiceBehavior(t *testing.T) {
	provider := newTestCollection().BuildServiceProvider()
	if _, ok := GetService[testMarker](provider); ok {
		t.Fatal("missing service must return false")
	}
	mustPanic(t, func() {
		GetRequiredService[testMarker](provider)
	})
}

func TestMultipleRegistrationsRemainDistinct(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerB{id: 2}
	})
	provider := services.BuildServiceProvider()

	items := GetServices[testMarker](provider)
	if len(items) != 2 {
		t.Fatalf("service count = %d, want 2", len(items))
	}
	if items[0].ID() != 1 || items[1].ID() != 2 {
		t.Fatalf("service ids = [%d %d], want [1 2]", items[0].ID(), items[1].ID())
	}
	again := GetServices[testMarker](provider)
	if again[0] != items[0] || again[1] != items[1] {
		t.Fatal("singleton registrations must keep their own cached instances")
	}
}

func TestScopedMultipleRegistrationsArePerScope(t *testing.T) {
	services := newTestCollection()
	services.AddScopeByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	services.AddScopeByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerB{id: 2}
	})
	provider := services.BuildServiceProvider()
	firstScope := provider.CreateScope().ServiceProvider()
	secondScope := provider.CreateScope().ServiceProvider()

	first := GetServices[testMarker](firstScope)
	again := GetServices[testMarker](firstScope)
	other := GetServices[testMarker](secondScope)
	if len(first) != 2 || len(again) != 2 || len(other) != 2 {
		t.Fatalf("unexpected scoped registration counts: %d %d %d", len(first), len(again), len(other))
	}
	if first[0] != again[0] || first[1] != again[1] {
		t.Fatal("scoped registrations must be cached within one scope")
	}
	if first[0] == other[0] || first[1] == other[1] {
		t.Fatal("scoped registrations must be isolated across scopes")
	}
	if first[0] == first[1] {
		t.Fatal("multiple scoped registrations must keep separate cache entries")
	}
}

func TestGetServicesRejectsWrongElementType(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return "not a marker"
	})
	provider := services.BuildServiceProvider()
	mustPanic(t, func() {
		GetServices[testMarker](provider)
	})
}

func TestInstanceRegistrationValidatesType(t *testing.T) {
	services := newTestCollection()
	services.AddsSingletonByInstance(core.TypeOf[testMarker](), "not a marker")
	mustPanic(t, func() {
		services.BuildServiceProvider()
	})
}

func TestFactoryResultValidatesType(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return "not a marker"
	})
	provider := services.BuildServiceProvider()
	mustPanic(t, func() {
		GetRequiredService[testMarker](provider)
	})
}

func TestConstructorInjection(t *testing.T) {
	services := newTestCollection()
	services.AddsSingletonByInstance(core.TypeOf[testDependency](), &testDep{value: "ok"})
	services.AddSingleton(core.TypeOf[*testConsumer](), core.TypeOf[*testConsumer]())
	provider := services.BuildServiceProvider()

	consumer := GetRequiredService[*testConsumer](provider)
	if consumer.Value() != "ok" {
		t.Fatalf("consumer dependency value = %q, want ok", consumer.Value())
	}
}

func TestSingletonCannotConsumeScopedService(t *testing.T) {
	services := newTestCollection()
	services.AddScope(core.TypeOf[*testScoped](), core.TypeOf[*testScoped]())
	services.AddSingleton(core.TypeOf[*testConsumerScoped](), core.TypeOf[*testConsumerScoped]())
	provider := services.BuildServiceProvider()
	mustPanic(t, func() {
		GetRequiredService[*testConsumerScoped](provider)
	})
}

func TestRegistrationReplacement(t *testing.T) {
	services := newTestCollection()
	services.AddsSingletonByInstance(core.TypeOf[testMarker](), &testMarkerA{id: 9})
	services.Replace(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)
	provider := services.BuildServiceProvider()
	if got := GetRequiredService[testMarker](provider).ID(); got != 2 {
		t.Fatalf("replacement id = %d, want 2", got)
	}

	factoryServices := newTestCollection()
	factoryServices.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 9}
	})
	factoryServices.ReplaceByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerB{id: 2}
	}, Singleton)
	factoryProvider := factoryServices.BuildServiceProvider()
	if got := GetRequiredService[testMarker](factoryProvider).ID(); got != 2 {
		t.Fatalf("factory replacement id = %d, want 2", got)
	}
}

func TestReplaceByServiceDescriptorAddsMissingService(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor_(core.TypeOf[testOther](), core.TypeOf[*testOtherImpl](), Singleton)
	services.ReplaceByServiceDescriptor(descriptor)
	provider := services.BuildServiceProvider()

	if got := GetRequiredService[testOther](provider).Other(); got != 42 {
		t.Fatalf("other service value = %d, want 42", got)
	}
}

func TestReplaceByServiceDescriptorReplacesExistingService(t *testing.T) {
	services := newTestCollection()
	services.AddsSingletonByInstance(core.TypeOf[testMarker](), &testMarkerA{id: 9})
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor_(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)
	services.ReplaceByServiceDescriptor(descriptor)
	provider := services.BuildServiceProvider()

	if got := GetRequiredService[testMarker](provider).ID(); got != 2 {
		t.Fatalf("descriptor replacement id = %d, want 2", got)
	}
}

func TestTryAddKeepsFirstRegistration(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	services.TryAdd(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)
	provider := services.BuildServiceProvider()
	if got := GetRequiredService[testMarker](provider).ID(); got != 1 {
		t.Fatalf("TryAdd replaced the first registration, id = %d", got)
	}
}

func TestDescriptorRegistrationCopiesInput(t *testing.T) {
	services := newTestCollection()
	descriptor := &ServiceDescriptor{}
	descriptor.Ctor_(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)
	services.TryAddByServiceDescriptor(descriptor)
	descriptor.Ctor_(core.TypeOf[testMarker](), core.TypeOf[*testMarkerA](), Singleton)
	provider := services.BuildServiceProvider()
	if got := GetRequiredService[testMarker](provider).ID(); got != 2 {
		t.Fatalf("registered descriptor changed after input mutation, id = %d", got)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	clone := services.Clone()
	clone.Replace(core.TypeOf[testMarker](), core.TypeOf[*testMarkerB](), Singleton)

	original := services.BuildServiceProvider()
	cloned := clone.BuildServiceProvider()
	if got := GetRequiredService[testMarker](original).ID(); got != 1 {
		t.Fatalf("original registration changed to id %d", got)
	}
	if got := GetRequiredService[testMarker](cloned).ID(); got != 2 {
		t.Fatalf("clone replacement id = %d, want 2", got)
	}
}

func TestDefaultServiceProviderFactory(t *testing.T) {
	services := newTestCollection()
	services.AddSingletonByFactory(core.TypeOf[testMarker](), func(core.IServiceProvider) any {
		return &testMarkerA{id: 1}
	})
	factory := &DefaultServiceProviderFactory{}
	factory.Ctor()
	provider := factory.CreateServiceProvider(factory.CreateBuilder(services))
	if got := GetRequiredService[testMarker](provider).ID(); got != 1 {
		t.Fatalf("factory-created provider resolved id %d", got)
	}
}

func TestCreateInstanceWithResolvedAndProvidedArguments(t *testing.T) {
	services := newTestCollection()
	services.AddsSingletonByInstance(core.TypeOf[testDependency](), &testDep{value: "resolved"})
	provider := services.BuildServiceProvider()

	created := CreateInstance[*testCreated](provider, "john", 36)
	if created.dependency.Value() != "resolved" || created.name != "john" || created.age != 36 {
		t.Fatalf("created instance = %#v", created)
	}

	pair := CreateInstance[*testPair](provider, "first", "second")
	if pair.first != "first" || pair.second != "second" {
		t.Fatalf("paired arguments = [%q %q]", pair.first, pair.second)
	}
}

func TestCreateInstanceMissingDependencyFailsFast(t *testing.T) {
	provider := newTestCollection().BuildServiceProvider()
	mustPanic(t, func() {
		CreateInstance[*testNeedsMissing](provider)
	})
	mustPanic(t, func() {
		CreateInstance[*testCreated](provider, nil)
	})
}

func TestCreateInstanceCircularDependencyFailsFast(t *testing.T) {
	provider := newTestCollection().BuildServiceProvider()
	mustPanic(t, func() {
		CreateInstance[*testCycleA](provider)
	})
}

func TestFactorySelfResolutionFailsFast(t *testing.T) {
	singletonServices := newTestCollection()
	singletonType := core.TypeOf[*testSelfSingleton]()
	singletonServices.AddSingletonByFactory(singletonType, func(provider core.IServiceProvider) any {
		return provider.GetRequiredService(singletonType)
	})
	singletonProvider := singletonServices.BuildServiceProvider()
	mustPanic(t, func() {
		GetRequiredService[*testSelfSingleton](singletonProvider)
	})

	transientServices := newTestCollection()
	transientType := core.TypeOf[*testSelfTransient]()
	transientServices.AddTransientByFactory(transientType, func(provider core.IServiceProvider) any {
		return provider.GetRequiredService(transientType)
	})
	transientProvider := transientServices.BuildServiceProvider()
	mustPanic(t, func() {
		GetRequiredService[*testSelfTransient](transientProvider)
	})
}
