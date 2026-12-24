# GO-NETCORE Dependency Injection Container

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/ginject.svg)](https://pkg.go.dev/github.com/go-netcore/ginject)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/ginject/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/ginject.svg?style=flat-square)](https://github.com/go-netcore/ginject/tags)

<div align="left">

[中文](README.md) | English

</div>

`ginject` is the dependency injection container of the GO-NETCORE framework for [Go](https://go.dev/). It provides explicit service registration, three service lifetimes, scope isolation, constructor injection, and deterministic resource disposal. It implements `core.IServiceProvider`, `core.IServiceScope`, and `core.IServiceScopeFactory` from `github.com/go-netcore/core`.

## Documentation

- [API Reference](https://pkg.go.dev/github.com/go-netcore/ginject)
- [Source repository](https://github.com/go-netcore/ginject)

## Requirements

- Go 1.21 or later.
- `github.com/go-netcore/core v1.0.8` or a compatible version.
- Any method prefixed with `Ctor` is treated as a constructor candidate; the container selects the first satisfiable constructor with the most parameters and invokes only that constructor.
- A parameterless `Ctor()` is only a zero-argument candidate; it is not invoked implicitly before another constructor.
- The container does not scan packages automatically. Every service must be registered explicitly.

## Installation

```bash
go get github.com/go-netcore/ginject@latest
```

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
)

type Greeter interface {
	Greet() string
}

type EnglishGreeter struct{}

func (*EnglishGreeter) Ctor() {}

func (*EnglishGreeter) Greet() string { return "hello" }

type App struct {
	greeter Greeter
}

func (*App) Ctor() {}

func (t *App) Ctor_(greeter Greeter) {
	t.greeter = greeter
}

func (t *App) Run() {
	fmt.Println(t.greeter.Greet())
}

func main() {
	services := &ginject.ServiceCollection{}
	services.Ctor()

	ginject.AddSingleton[Greeter, *EnglishGreeter](services)
	ginject.AddTransient[*App, *App](services)

	provider := services.BuildServiceProvider()
	defer func() {
		if disposable, ok := provider.(core.IDisposable); ok {
			disposable.Dispose()
		}
	}()

	app := ginject.GetRequiredService[*App](provider)
	app.Run()
}
```

`BuildServiceProvider()` builds a read-only resolution snapshot from the current registrations; later mutations of the collection do not affect an existing provider.

## Lifetimes

| Lifetime | Instance scope | Disposal |
| --- | --- | --- |
| `Singleton` | One instance per provider | `Dispose()` on the provider |
| `Scope` | One instance per scope; isolated between scopes | `Dispose()` on the scope |
| `Transient` | A new instance on every resolution | The resolving root provider or scope, via `Dispose()` |

```go
type RequestContext struct{}

func (*RequestContext) Ctor() {}

ginject.AddScope[*RequestContext, *RequestContext](services)
provider := services.BuildServiceProvider()

scope := provider.CreateScope()
defer func() {
	if disposable, ok := scope.(core.IDisposable); ok {
		disposable.Dispose()
	}
}()

ctx := ginject.GetRequiredService[*RequestContext](scope.ServiceProvider())
_ = ctx
```

A scope must not be reused across requests or retained by long-lived goroutines. Disposed scopes and providers reject new resolutions.

## Resource Disposal

The container only tracks instances it creates that implement `core.IDisposable`, and disposes them synchronously in reverse creation order. Disposal is idempotent. Because `Dispose()` does not return an error, implementations are responsible for handling cleanup errors. A panic from one resource is recovered without interrupting disposal of the remaining resources; the container does not log or report the panic.

- Scoped services, transient services, and their dependencies resolved within a scope are disposed by that scope's `Dispose()`.
- Singletons and their dependencies, as well as transient services and their dependencies resolved from the root provider, are disposed by the root provider's `Dispose()`.
- Instances supplied through `AddsSingletonByInstance` remain owned by the caller and are not disposed by the container.
- Resources created inside a factory but not returned to the container must be managed by the factory or caller.

## Registration and Resolution

Generic APIs are convenient for application code. `core.Type` APIs are useful when runtime type metadata is required.

```go
import "github.com/go-netcore/core"

services.AddSingleton(core.TypeOf[Greeter](), core.TypeOf[*EnglishGreeter]())
service := provider.GetRequiredService(core.TypeOf[Greeter]())

greeter := ginject.GetRequiredService[Greeter](provider)
optional, ok := ginject.GetService[Greeter](provider)
all := ginject.GetServices[Greeter](provider)

_, _, _ = service, optional, ok
_, _ = greeter, all
```

| API | Purpose |
| --- | --- |
| `AddSingleton` / `AddScope` / `AddTransient` | Register a service by implementation type |
| `AddSingletonByFactory` / `AddScopeByFactory` / `AddTransientByFactory` | Register a service by factory; the factory runs on first resolution |
| `AddsSingletonByInstance` | Register an existing external instance; ownership remains with the caller |
| `AddRuntime` | Register a runtime construction rule, including fallback creation for concrete generic types |
| `TryAdd` / `TryAddByFactory` / `TryAddByServiceDescriptor` | Register only when the service type is absent |
| `Replace` / `ReplaceByFactory` / `ReplaceByServiceDescriptor` | Replace an existing registration, or add it when absent |
| `Clone` | Copy the current registration collection |
| `GetService[T]` | Optional resolution; returns the zero value and `false` when absent |
| `GetRequiredService[T]` | Required resolution; panics when absent |
| `GetServices[T]` | Resolve every registration of a service type in registration order |
| `CreateInstance[T]` | Create a target type after completing constructor arguments from the container |
| `Dispose()` on `provider` / `scope` (`core.IDisposable`) | Deterministically release resources owned by the container |

`GetServices[T]` requires multiple registrations of the same service type and returns an empty slice when none exist. A factory result must be assignable to the registered service type; otherwise resolution panics.

### Runtime construction registration

`AddRuntime(serviceType, lifetime)` registers a runtime construction rule. Lifetimes remain `Singleton`, `Scope`, and `Transient`. The rule shares the normal lifetime caching, scope constraints, and disposal tracking, while the instance is created through `IServiceProvider.CreateInstance`.

When the registered type is a closed generic type, the container treats it as a generic definition token. Resolving another closed type with the same generic definition through `GetService` calls `CreateInstance` with the requested closed type. For example:

```go
services.AddRuntime(core.TypeOf[*GenericService[any]](), ginject.Singleton)

service := ginject.GetRequiredService[*GenericService[Request]](provider)
```

Runtime rules follow these precedence rules and boundaries:

- An explicit registration for the same type always takes precedence, even when added after `AddRuntime`.
- When multiple runtime rules match the same generic definition, the first registered rule wins.
- Runtime rules affect singular `GetService` resolution only and do not add entries to `GetServices`.
- Generic matching ignores closed type arguments while preserving pointer, value-type, and generic-definition distinctions; `T` and `*T` do not match each other.
- `AddRuntime` validates at registration time that the type can be instantiated by `IServiceProvider.CreateInstance` and served by a runtime rule: nil types, interfaces (including pointers to interfaces), container-reserved types `core.IServiceProvider` and `core.IServiceScopeFactory`, and slice types reserved for `GetServices` panic immediately. Concrete types without constructors, pointers, maps, channels, functions, arrays, basic types, and structs produce zero values under the normal `CreateInstance` rules and are not rejected early. Interfaces such as `ILogger[T]` cannot be registered with `AddRuntime`, and Go reflection cannot synthesize `*GenericLogger[T]` from `*GenericLogger[any]` at runtime. Register a concrete closed type or an explicit implementation instead.
- Constructor dependency availability depends on the final container registrations, so it is validated when the actual closed type is resolved; dependencies may be registered after `AddRuntime`.
- Registered constructor dependencies are resolved through the current scope, so singletons depending on scoped services and root resolution of scoped services still panic. Unregistered concrete dependencies are created directly according to the normal `CreateInstance` behavior.
- As with `CreateInstance`, only the instance returned to the container is tracked for disposal; nested unregistered `IDisposable` dependencies created recursively are not tracked separately.
- A `Transient` runtime service repeats reflection construction on every resolution and is slower than a compiled constructor node. Prefer explicit or factory registrations on hot paths.

## Constructor Injection

`ginject` selects the first constructor, ordered by descending parameter count, for which every parameter can be satisfied. Constructor arguments may come from the container or from `CreateInstance` in parameter order.

Only the selected constructor is invoked. The container does not invoke a parameterless `Ctor()` implicitly before calling a parameterized `Ctor_` constructor. When multiple constructors need shared initialization, call a shared initialization method explicitly instead of relying on `Ctor()` running first.

```go
type Report struct {
	greeter Greeter
	name    string
}

func (*Report) Ctor() {}

func (t *Report) Ctor_(greeter Greeter, name string) {
	t.greeter = greeter
	t.name = name
}

report := ginject.CreateInstance[*Report](provider, "daily")
_ = report
```

Circular dependencies are not resolved automatically and cause a panic when detected. A singleton must not depend on a scoped service, and a root provider must not resolve a scoped service directly. Such services must be resolved inside the same scope.

## Resolution Engine

On first resolution, the container compiles the visitor node graph into reusable resolver closures and caches them for the current provider. Subsequent resolutions reuse the compiled paths.

## Concurrency and Boundaries

- A built `core.IServiceProvider` supports concurrent resolution; first construction of a singleton or scoped service is performed exactly once.
- `core.IServiceProvider` and `core.IServiceScopeFactory` are reserved container services supplied automatically; explicit registrations cause `BuildServiceProvider` to panic.
- A `ServiceCollection` must not be modified concurrently during registration.
- A provider is a read-only registration snapshot. Complete registrations during startup before exposing the provider.
- A scope is not a general-purpose concurrency boundary. Do not use it after its request completes or share it between requests.
- Construction and dependency resolution use reflection. Validate latency-sensitive paths with benchmarks and prefer factory registration where appropriate.
- The provider passed to a factory carries resolution context. Use it only during factory execution and do not retain it.

### Never share a factory's provider across concurrent goroutines

**Do not start multiple goroutines inside a factory callback and let them share the passed `provider` to resolve services concurrently.** The provider carries the active resolution-chain context and is intended for synchronous use only within that factory invocation. This pattern is pathological, invalid, and unsupported; the container may misclassify concurrent waits on the same resolution chain as a cross-goroutine circular dependency and panic.

Incorrect example:

```go
services.AddSingletonByFactory(core.TypeOf[*Service](), func(provider core.IServiceProvider) any {
	go func() {
		provider.GetRequiredService(core.TypeOf[*Dependency]())
	}()
	go func() {
		provider.GetRequiredService(core.TypeOf[*Dependency]())
	}()
	return &Service{}
})
```

The container makes no behavior guarantee for this pattern. Resolve dependencies synchronously inside the factory and return the instance. If concurrent resolution is required, perform it from normal application paths using the built provider instead of sharing the factory-provided provider across goroutines.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
