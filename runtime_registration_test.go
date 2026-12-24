package ginject

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-netcore/core"
)

type runtimeTestDependency struct{}

func (*runtimeTestDependency) Ctor() {}

type runtimeTestGeneric[T any] struct {
	value T
}

func (*runtimeTestGeneric[T]) Ctor() {}

type runtimeTestDependentGeneric[T any] struct {
	dependency *runtimeTestDependency
}

func (*runtimeTestDependentGeneric[T]) Ctor() {}

func (t *runtimeTestDependentGeneric[T]) Ctor_(dependency *runtimeTestDependency) {
	t.dependency = dependency
}

type runtimeTestOtherGeneric[T any] struct{}

func (*runtimeTestOtherGeneric[T]) Ctor() {}

type runtimeTestGenericContract[T any] interface {
	RuntimeValue() T
}

type runtimeTestNoCtor struct {
	value int
}

type runtimeTestDependencyContract interface {
	RuntimeDependency()
}

type runtimeTestDependencyImpl struct{}

func (*runtimeTestDependencyImpl) RuntimeDependency() {}

type runtimeTestDependencyConsumer struct {
	dependency runtimeTestDependencyContract
}

func (t *runtimeTestDependencyConsumer) Ctor_(dependency runtimeTestDependencyContract) {
	t.dependency = dependency
}

type runtimeTestCycle struct{}

func (*runtimeTestCycle) Ctor() {}

func (*runtimeTestCycle) Ctor_(dependency *runtimeTestCycle) {}

type runtimeTestConcurrentGeneric[T any] struct{}

var runtimeTestConcurrentBuilds int32

func (*runtimeTestConcurrentGeneric[T]) Ctor() {
	atomic.AddInt32(&runtimeTestConcurrentBuilds, 1)
}

type runtimeTestDisposableGeneric[T any] struct {
	disposed int32
}

func (*runtimeTestDisposableGeneric[T]) Ctor() {}

func (t *runtimeTestDisposableGeneric[T]) Dispose() {
	atomic.AddInt32(&t.disposed, 1)
}

func TestAddRuntimeResolvesGenericConcreteTypes(t *testing.T) {
	services := newTestCollection()
	AddRuntime[*runtimeTestGeneric[any]](services, Transient)
	provider := services.BuildServiceProvider()

	first := GetRequiredService[*runtimeTestGeneric[int]](provider)
	second := GetRequiredService[*runtimeTestGeneric[string]](provider)
	if first == nil || second == nil {
		t.Fatal("runtime generic service was not created")
	}
}

func TestAddRuntimeHonorsLifetimes(t *testing.T) {
	t.Run("singleton", func(t *testing.T) {
		services := newTestCollection()
		services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Singleton)
		provider := services.BuildServiceProvider()

		first := GetRequiredService[*runtimeTestGeneric[int]](provider)
		second := GetRequiredService[*runtimeTestGeneric[int]](provider)
		if first != second {
			t.Fatal("runtime singleton returned different instances")
		}

		word := GetRequiredService[*runtimeTestGeneric[string]](provider)
		if word == nil {
			t.Fatal("runtime singleton did not resolve another closed generic type")
		}
	})

	t.Run("scope", func(t *testing.T) {
		services := newTestCollection()
		services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Scope)
		provider := services.BuildServiceProvider()

		mustPanicContaining(t, "cannot resolve scope service", func() {
			_ = provider.GetRequiredService(core.TypeOf[*runtimeTestGeneric[int]]())
		})

		firstScope := provider.CreateScope()
		first := GetRequiredService[*runtimeTestGeneric[int]](firstScope.ServiceProvider())
		if again := GetRequiredService[*runtimeTestGeneric[int]](firstScope.ServiceProvider()); again != first {
			t.Fatal("runtime scope service was not shared within one scope")
		}

		secondScope := provider.CreateScope()
		second := GetRequiredService[*runtimeTestGeneric[int]](secondScope.ServiceProvider())
		if second == first {
			t.Fatal("runtime scope service leaked across scopes")
		}
		disposeTestScope(t, firstScope)
		disposeTestScope(t, secondScope)
	})

	t.Run("transient", func(t *testing.T) {
		services := newTestCollection()
		services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Transient)
		provider := services.BuildServiceProvider()

		first := GetRequiredService[*runtimeTestGeneric[int]](provider)
		second := GetRequiredService[*runtimeTestGeneric[int]](provider)
		if first == second {
			t.Fatal("runtime transient returned the same instance")
		}
	})
}

func TestAddRuntimeExplicitRegistrationWinsAndTryAddIgnoresRules(t *testing.T) {
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Transient)
	explicit := &runtimeTestGeneric[int]{value: 42}
	services.AddsSingletonByInstance(core.TypeOf[*runtimeTestGeneric[int]](), explicit)
	provider := services.BuildServiceProvider()

	if got := GetRequiredService[*runtimeTestGeneric[int]](provider); got != explicit {
		t.Fatal("explicit registration did not win over runtime rule")
	}
	if got := GetRequiredService[*runtimeTestGeneric[string]](provider); got == nil {
		t.Fatal("runtime rule did not resolve an uncovered closed generic type")
	}

	tryServices := newTestCollection()
	tryServices.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Transient)
	tryServices.TryAdd(core.TypeOf[*runtimeTestGeneric[int]](), core.TypeOf[*runtimeTestGeneric[int]](), Singleton)
	tryProvider := tryServices.BuildServiceProvider()
	first := GetRequiredService[*runtimeTestGeneric[int]](tryProvider)
	second := GetRequiredService[*runtimeTestGeneric[int]](tryProvider)
	if first != second {
		t.Fatal("TryAdd did not add an explicit registration alongside a runtime rule")
	}
}

func TestAddRuntimeMatchesGenericDefinitionAndRejectsInterfaceTokens(t *testing.T) {
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Transient)
	provider := services.BuildServiceProvider()

	if got := GetRequiredService[*runtimeTestGeneric[int]](provider); got == nil {
		t.Fatal("runtime rule did not match a closed generic type")
	}
	if _, ok := GetService[*runtimeTestOtherGeneric[int]](provider); ok {
		t.Fatal("runtime rule matched a different generic definition")
	}
	if _, ok := GetService[runtimeTestGeneric[int]](provider); ok {
		t.Fatal("runtime rule did not distinguish pointer and value types")
	}
	if all := GetServices[*runtimeTestGeneric[int]](provider); len(all) != 0 {
		t.Fatalf("GetServices returned %d runtime fallback entries, want 0", len(all))
	}

	mustPanicContaining(t, "must be a concrete type", func() {
		newTestCollection().AddRuntime(core.TypeOf[runtimeTestGenericContract[int]](), Transient)
	})
}

func TestAddRuntimeValidatesRegistrationType(t *testing.T) {
	mustPanicContaining(t, "service type cannot be nil", func() {
		newTestCollection().AddRuntime(nil, Transient)
	})
	mustPanicContaining(t, "must be a concrete type creatable by IServiceProvider.CreateInstance", func() {
		newTestCollection().AddRuntime(core.TypeOf[runtimeTestGenericContract[int]](), Transient)
	})
	mustPanicContaining(t, "must be a concrete type creatable by IServiceProvider.CreateInstance", func() {
		newTestCollection().AddRuntime(core.TypeOf[*runtimeTestGenericContract[int]](), Transient)
	})
	mustPanicContaining(t, "must be a concrete type creatable by IServiceProvider.CreateInstance", func() {
		newTestCollection().AddRuntime(core.TypeOf[**runtimeTestGenericContract[int]](), Transient)
	})
	mustPanicContaining(t, "reserved by the container", func() {
		newTestCollection().AddRuntime(core.TypeOf[core.IServiceProvider](), Transient)
	})
	mustPanicContaining(t, "reserved by the container", func() {
		newTestCollection().AddRuntime(core.TypeOf[core.IServiceScopeFactory](), Transient)
	})
	mustPanicContaining(t, "cannot be a slice type", func() {
		newTestCollection().AddRuntime(core.TypeOf[[]int](), Transient)
	})
	mustPanicContaining(t, "cannot be a slice type", func() {
		newTestCollection().AddRuntime(core.TypeOf[*[]int](), Transient)
	})
	mustPanicContaining(t, "Invalid runtime service lifetime", func() {
		newTestCollection().AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), -1)
	})
}

func TestAddRuntimeAcceptsTypesCreateInstanceCanCreate(t *testing.T) {
	tests := []struct {
		name        string
		service     core.Type
		wantPointer bool
	}{
		{name: "struct without constructor", service: core.TypeOf[runtimeTestNoCtor]()},
		{name: "pointer without constructor", service: core.TypeOf[*runtimeTestNoCtor](), wantPointer: true},
		{name: "map", service: core.TypeOf[map[string]int]()},
		{name: "chan", service: core.TypeOf[chan int]()},
		{name: "func", service: core.TypeOf[func()]()},
		{name: "scalar", service: core.TypeOf[int]()},
		{name: "array", service: core.TypeOf[[2]int]()},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			services := newTestCollection()
			services.AddRuntime(testCase.service, Transient)
			provider := services.BuildServiceProvider()

			created := provider.GetService(testCase.service)
			if created == nil {
				t.Fatal("runtime service returned nil")
			}
			if !core.GetType(created).Equals(testCase.service) {
				t.Fatalf("runtime service type = %T, want %s", created, testCase.service.FullName())
			}
			value := reflect.ValueOf(created)
			if testCase.wantPointer {
				if value.Kind() != reflect.Pointer || value.IsNil() {
					t.Fatalf("runtime pointer service = %#v, want non-nil pointer", created)
				}
				return
			}
			if !value.IsZero() {
				t.Fatalf("runtime zero-value service = %#v, want zero value", created)
			}
		})
	}
}

func TestAddRuntimeDefersConstructorDependencyValidationToResolution(t *testing.T) {
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestDependencyConsumer](), Transient)
	provider := services.BuildServiceProvider()
	mustPanicContaining(t, "no constructor matches", func() {
		_ = GetRequiredService[*runtimeTestDependencyConsumer](provider)
	})

	services.AddsSingletonByInstance(
		core.TypeOf[runtimeTestDependencyContract](),
		&runtimeTestDependencyImpl{},
	)
	provider = services.BuildServiceProvider()
	consumer := GetRequiredService[*runtimeTestDependencyConsumer](provider)
	if consumer.dependency == nil {
		t.Fatal("runtime construction did not resolve a dependency registered after AddRuntime")
	}
}

func TestAddRuntimeRespectsScopeDependencyRules(t *testing.T) {
	services := newTestCollection()
	services.AddScope(core.TypeOf[*runtimeTestDependency](), core.TypeOf[*runtimeTestDependency]())
	services.AddRuntime(core.TypeOf[*runtimeTestDependentGeneric[any]](), Transient)
	provider := services.BuildServiceProvider()

	mustPanicContaining(t, "cannot resolve scope service", func() {
		_ = provider.GetRequiredService(core.TypeOf[*runtimeTestDependentGeneric[int]]())
	})

	scope := provider.CreateScope()
	resolved := GetRequiredService[*runtimeTestDependentGeneric[int]](scope.ServiceProvider())
	if resolved.dependency == nil {
		t.Fatal("runtime-created service did not receive its scope dependency")
	}
	disposeTestScope(t, scope)

	singletonServices := newTestCollection()
	singletonServices.AddScope(core.TypeOf[*runtimeTestDependency](), core.TypeOf[*runtimeTestDependency]())
	singletonServices.AddRuntime(core.TypeOf[*runtimeTestDependentGeneric[any]](), Singleton)
	singletonProvider := singletonServices.BuildServiceProvider()
	mustPanicContaining(t, "cannot resolve scope service", func() {
		_ = singletonProvider.GetRequiredService(core.TypeOf[*runtimeTestDependentGeneric[int]]())
	})
}

func TestAddRuntimeDetectsCircularDependencies(t *testing.T) {
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestCycle](), Transient)
	provider := services.BuildServiceProvider()

	mustPanicContaining(t, "circular dependency", func() {
		_ = GetRequiredService[*runtimeTestCycle](provider)
	})
}

func TestAddRuntimeSingletonConcurrentExactlyOnce(t *testing.T) {
	atomic.StoreInt32(&runtimeTestConcurrentBuilds, 0)
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestConcurrentGeneric[any]](), Singleton)
	provider := services.BuildServiceProvider()

	const workers = 32
	results := make([]*runtimeTestConcurrentGeneric[int], workers)
	var wait sync.WaitGroup
	start := make(chan struct{})
	for i := range results {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			<-start
			results[index] = GetRequiredService[*runtimeTestConcurrentGeneric[int]](provider)
		}(i)
	}
	close(start)
	wait.Wait()

	for i := 1; i < len(results); i++ {
		if results[i] != results[0] {
			t.Fatal("concurrent runtime singleton resolutions returned different instances")
		}
	}
	if got := atomic.LoadInt32(&runtimeTestConcurrentBuilds); got != 1 {
		t.Fatalf("runtime singleton was constructed %d times, want 1", got)
	}
}

func TestAddRuntimeDisposesWithLifetimeOwner(t *testing.T) {
	scopeServices := newTestCollection()
	scopeServices.AddRuntime(core.TypeOf[*runtimeTestDisposableGeneric[any]](), Scope)
	provider := scopeServices.BuildServiceProvider()
	scope := provider.CreateScope()
	scoped := GetRequiredService[*runtimeTestDisposableGeneric[int]](scope.ServiceProvider())
	disposeTestScope(t, scope)
	if got := atomic.LoadInt32(&scoped.disposed); got != 1 {
		t.Fatalf("runtime scope disposable disposed %d times, want 1", got)
	}

	singletonServices := newTestCollection()
	singletonServices.AddRuntime(core.TypeOf[*runtimeTestDisposableGeneric[any]](), Singleton)
	singletonProvider := singletonServices.BuildServiceProvider()
	singleton := GetRequiredService[*runtimeTestDisposableGeneric[int]](singletonProvider)
	if disposable, ok := singletonProvider.(core.IDisposable); ok {
		disposable.Dispose()
	}
	if got := atomic.LoadInt32(&singleton.disposed); got != 1 {
		t.Fatalf("runtime singleton disposable disposed %d times, want 1", got)
	}
}

func TestAddRuntimeRulesAreCloned(t *testing.T) {
	services := newTestCollection()
	services.AddRuntime(core.TypeOf[*runtimeTestGeneric[any]](), Transient)
	clone := services.Clone()
	provider := clone.BuildServiceProvider()
	if got := GetRequiredService[*runtimeTestGeneric[int]](provider); got == nil {
		t.Fatal("cloned collection did not preserve runtime rules")
	}
}
