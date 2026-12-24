// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package ginject implements dependency injection for the GO-NETCORE framework.
//
// The package provides explicit service registration, singleton, scoped, and
// transient lifetimes, constructor injection, scoped resolution, and
// deterministic resource disposal. It implements core.IServiceProvider,
// core.IServiceScope, and core.IServiceScopeFactory from
// github.com/go-netcore/core.
//
// # Requirements
//
// Go 1.21 or later and github.com/go-netcore/core v1.0.8 or a compatible
// version are required.
//
// Types registered by type follow the constructor convention from the core
// package: any method whose name starts with Ctor is a constructor candidate.
// The container selects the first satisfiable constructor by descending
// parameter count and invokes only that constructor. A parameterless Ctor is
// not invoked implicitly before another constructor. Factory and existing
// instance registrations do not require a constructor.
//
// # Quick start
//
//	package main
//
//	import (
//		"fmt"
//
//		"github.com/go-netcore/core"
//		"github.com/go-netcore/ginject"
//	)
//
//	type Greeter interface {
//		Greet() string
//	}
//
//	type EnglishGreeter struct{}
//
//	func (*EnglishGreeter) Ctor() {}
//
//	func (*EnglishGreeter) Greet() string { return "hello" }
//
//	type App struct {
//		greeter Greeter
//	}
//
//	func (*App) Ctor() {}
//
//	func (t *App) Ctor_(greeter Greeter) {
//		t.greeter = greeter
//	}
//
//	func main() {
//		services := &ginject.ServiceCollection{}
//		services.Ctor()
//
//		ginject.AddSingleton[Greeter, *EnglishGreeter](services)
//		ginject.AddTransient[*App, *App](services)
//
//		provider := services.BuildServiceProvider()
//		defer func() {
//			if disposable, ok := provider.(core.IDisposable); ok {
//				disposable.Dispose()
//			}
//		}()
//
//		app := ginject.GetRequiredService[*App](provider)
//		fmt.Println(app.greeter.Greet())
//	}
//
// The program prints "hello".
//
// # Lifetimes
//
// Singleton returns one instance for the lifetime of the provider. Scope returns
// one instance per core.IServiceScope and isolates different scopes. Transient
// creates a new instance for every resolution.
//
// # Registration
//
// The generic helpers provide compile-time service and implementation types:
//
//	ginject.AddSingleton[Greeter, *EnglishGreeter](services)
//	ginject.AddScope[*RequestContext, *RequestContext](services)
//	ginject.AddTransient[*App, *App](services)
//	ginject.AddSingletonByFactory[Greeter](func(core.IServiceProvider) Greeter {
//		return &EnglishGreeter{}
//	}, services)
//
// The ServiceCollection methods accept core.Type values when runtime type
// metadata is required:
//
//	services.AddSingleton(core.TypeOf[Greeter](), core.TypeOf[*EnglishGreeter]())
//	services.AddsSingletonByInstance(core.TypeOf[Greeter](), &EnglishGreeter{})
//	services.TryAdd(core.TypeOf[*App](), core.TypeOf[*App](), ginject.Transient)
//	services.Replace(core.TypeOf[Greeter](), core.TypeOf[*EnglishGreeter](), ginject.Singleton)
//
// Add*ByFactory registrations are lazy and run on first resolution. Instances
// supplied through AddsSingletonByInstance remain owned by the caller. TryAdd
// retains an existing registration, while Replace updates it or adds it when
// absent.
//
// Complete registration before calling BuildServiceProvider. The provider
// snapshots the registrations, so later mutations of the ServiceCollection do
// not affect an existing provider.
//
// # Runtime registration
//
// AddRuntime registers a concrete type as a runtime construction rule. The
// lifetime remains Singleton, Scope, or Transient. A closed generic type can
// serve as a generic definition token: when another closed type with the same
// generic definition is resolved, the container creates the requested type
// through IServiceProvider.CreateInstance and caches it according to the
// registered lifetime.
//
//	services.AddRuntime(core.TypeOf[*GenericService[any]](), ginject.Singleton)
//	service := ginject.GetRequiredService[*GenericService[Request]](provider)
//
// Explicit registrations always take precedence over runtime rules. Runtime
// rules affect singular GetService resolution only; GetServices continues to
// return explicitly registered entries. Registration validates that the type
// can be instantiated by IServiceProvider.CreateInstance: nil types, interface
// tokens (including pointers to interfaces), container-reserved types, and
// slice types (which are reserved for GetServices) are rejected immediately.
// Go reflection cannot synthesize a closed generic implementation type at
// runtime, so register a concrete closed type or an explicit implementation
// when interface mapping is required. Constructor dependency availability is
// checked when the provider resolves the actual closed type, because
// dependencies may be registered after AddRuntime.
//
// Runtime construction follows constructor injection through the container for
// registered dependencies, so scope rules and circular-dependency detection
// still apply. Unregistered constructor dependencies are created directly by
// CreateInstance, matching its normal behavior. Only the value returned to the
// container is tracked for disposal; nested unregistered disposables created by
// CreateInstance are not tracked separately.
//
// # Resolution
//
//	app := ginject.GetRequiredService[*App](provider)
//	greeter, ok := ginject.GetService[Greeter](provider)
//	all := ginject.GetServices[Greeter](provider)
//	raw := provider.GetRequiredService(core.TypeOf[Greeter]())
//
// GetRequiredService panics when a service cannot be resolved. GetService
// returns the zero value and false when it is absent. GetServices returns all
// registrations of a service type in registration order, or an empty slice when
// none exist.
//
// # Scopes and disposal
//
// A scoped service is resolved from a scope provider:
//
//	scope := provider.CreateScope()
//	ctx := ginject.GetRequiredService[*RequestContext](scope.ServiceProvider())
//	if disposable, ok := scope.(core.IDisposable); ok {
//		disposable.Dispose()
//	}
//
// The container owns values it creates that implement core.IDisposable.
// Resources are disposed in reverse creation order. Disposal is idempotent,
// and a panic from one resource is isolated so remaining resources are still
// disposed.
//
// Singletons and dependencies created for them are disposed by the provider.
// Scoped and transient services are disposed by the scope or provider that
// resolved them. Instances supplied through AddsSingletonByInstance are not
// disposed by the container.
//
// A disposed scope or provider rejects further resolution.
//
// # Constructor injection
//
// The container selects and invokes only the satisfiable constructor with the
// most parameters. A parameterless Ctor is not invoked implicitly before a
// parameterized constructor. CreateInstance creates a target type by resolving
// missing constructor arguments from the provider; caller-supplied arguments
// are matched in constructor parameter order:
//
//	type Report struct{}
//
//	func (*Report) Ctor() {}
//
//	func (t *Report) Ctor_(greeter Greeter, name string) {
//		// initialize Report
//	}
//
//	report := ginject.CreateInstance[*Report](provider, "daily")
//
// Circular dependencies are not supported and cause a panic when detected. A
// singleton must not depend on a scoped service, and a root provider must not
// resolve a scoped service directly.
//
// # Resolution engine and concurrency
//
// The container uses a single dynamic resolution engine. It compiles visitor
// nodes into reusable resolver closures when a service is first resolved,
// caches the compiled graph for the provider, and does not emit native
// machine code.
//
// A built provider supports concurrent resolution, and first construction of a
// singleton or scoped service is performed exactly once. A ServiceCollection
// must not be modified concurrently during registration. A scope should be
// limited to one request or operation and must not be reused after it is disposed.
//
// core.IServiceProvider and core.IServiceScopeFactory are reserved container
// services and are supplied automatically. Explicit registrations for either
// type cause BuildServiceProvider to panic.
//
// The provider passed to a factory callback carries the active resolution
// chain and is intended only for synchronous use within that factory call. Do
// not start multiple goroutines that share this provider to resolve services
// concurrently. That usage is pathological and unsupported, and may be misreported as a
// cross-goroutine circular dependency.
//
// # Core types
//
// The main public types are IServiceCollection, ServiceCollection,
// ServiceDescriptor, IServiceProviderFactory, DefaultServiceProviderFactory,
// and AnyFactory. Providers and scopes implement core.IDisposable; call
// Dispose to release container-owned resources.
package ginject
