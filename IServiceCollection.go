// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ginject

import "github.com/go-netcore/core"

//***************************************************************************
//* IServiceCollection
//*
//* Create by 18lii 2022-3-9
//*
//* The basic interface for DI contracts provides collection methods
//*  and supports registration for three lifetimes:
//* 1. Singleton
//* 2. Transient
//* 3. Scope
//*
//***************************************************************************

// IServiceCollection provides registration methods for dependency injection
// container to collect service information. It's an abstraction of service
// registration classes for dependency injection.
//
// Service implementation types use methods prefixed with Ctor as constructor
// candidates. The container invokes only the selected satisfiable constructor;
// a parameterless Ctor is not run implicitly before another constructor.
type IServiceCollection interface {
	// AddSingleton registers a singleton service to the dependency injection
	// container, and the implementation type must be a concrete implementation
	// of the service type, otherwise an exception will be thrown;
	//
	// Services registered with this method always return the same instance on
	// every resolution request.
	AddSingleton(serviceType core.Type, implementationType core.Type)
	// AddsSingletonByInstance registers a singleton service to the dependency
	// injection container, and the implementation instance must be a concrete
	// implementation of the service type, otherwise an exception will be thrown;
	//
	// Services registered with this method always return the same instance on
	// every resolution request.
	AddsSingletonByInstance(serviceType core.Type, implementationInstance any)
	// AddSingletonByFactory registers a singleton service to the dependency
	// injection container using a factory delegate. The factory delegate must
	// return an instance that is a concrete implementation of the specified
	// service type; otherwise an exception will be thrown. The service instance
	// is lazily instantiated at runtime when the factory delegate is first invoked.
	//
	// Services registered with this method always return the same instance on
	// every resolution request.
	AddSingletonByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any])
	// AddScope registers a scope service to the dependency injection container,
	// and the implementation type must be a concrete implementation of the service
	// type, otherwise an exception will be thrown;
	//
	// Services registered with this method always return the same instance on
	// every resolution request within the same IServiceScope instance.
	AddScope(serviceType core.Type, implementationType core.Type)
	// AddScopeByFactory registers a scope service to the dependency injection
	// container using a factory delegate. The factory delegate must return an
	// instance that is a concrete implementation of the specified service type;
	// otherwise an exception will be thrown. The service instance is lazily
	// instantiated at runtime when the factory delegate is first invoked.
	//
	// Services registered with this method always return the same instance on
	// every resolution request within the same IServiceScope instance.
	AddScopeByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any])
	// AddTransient registers a transient service to the dependency injection
	// container, and the implementation type must be a concrete implementation
	// of the service type; otherwise an exception will be thrown;
	//
	// Services registered with this method always return the new instance on
	// every resolution request.
	AddTransient(serviceType core.Type, implementationType core.Type)
	// AddTransientByFactory registers a transient service to the dependency
	// injection container using a factory delegate. The factory delegate must
	// return an instance that is a concrete implementation of the specified
	// service type; otherwise an exception will be thrown.
	//
	// Services registered with this method always return the new instance on
	// every resolution request.
	AddTransientByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any])
	// AddRuntime registers a runtime construction rule for a concrete service
	// type. For a closed generic token, singular resolution of another closed
	// type with the same generic definition creates the requested type through
	// IServiceProvider.CreateInstance and caches it according to lifetime.
	// Types that CreateInstance cannot instantiate, including interfaces,
	// pointers to interfaces, container-reserved types, and slice types reserved
	// for GetServices, are rejected during registration.
	//
	// Explicit registrations always take precedence, and runtime rules do not
	// add entries to GetServices.
	AddRuntime(serviceType core.Type, lifetime int)
	// Replace an existing service registration of the specified type in the
	// dependency injection container. If the service type does not exist in
	// the container, it will register the service with the provided implementation.
	//
	// 'lifetime': Singleton = 0, Scope = 1, Transient = 2
	Replace(serviceType core.Type, implementationType core.Type, lifeTime int)
	// ReplaceByFactory replaces an existing service registration of the specified
	// type in the dependency injection container. If the service type does not
	// exist in the container, it will register the new service with the provided
	// implementation.
	//
	// 'lifetime': Singleton = 0, Scope = 1, Transient = 2
	ReplaceByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any], lifeTime int)
	// TryAdd attempts to register a service with the dependency injection
	// container. If a service of the specified type is already registered,
	// the container retains the original registration; otherwise, it adds
	// the new service with the provided implementation.
	//
	// 'lifetime': Singleton = 0, Scope = 1, Transient = 2
	TryAdd(serviceType core.Type, implementationType core.Type, lifeTime int)
	// TryAddByFactory attempts to register a service with the dependency
	// injection container. If a service of the specified type is already
	// registered, the container retains the original registration; otherwise,
	// it adds the new service with the provided implementation.
	//
	// 'lifetime': Singleton = 0, Scope = 1, Transient = 2
	TryAddByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any], lifeTime int)
	// TryAddByServiceDescriptor attempts to register a service
	// with the dependency injection container by a descriptor.
	// If a service type of the descriptor is already registered,
	// the container retains the original registration; otherwise,
	// it adds the new service with the descriptor.
	TryAddByServiceDescriptor(descriptor *ServiceDescriptor)
	// ReplaceByServiceDescriptor replaces an existing service
	// registration with the dependency injection container by
	// a descriptor. If the service type does not exist in the
	// container, it will register the service with the provided
	// descriptor.
	ReplaceByServiceDescriptor(descriptor *ServiceDescriptor)
	// Clone a new instance same to current.
	Clone() IServiceCollection
	// BuildServiceProvider builds the dependency injection container after
	// all services are registered. core.IServiceProvider and
	// core.IServiceScopeFactory are reserved container services; an explicit
	// registration for either type causes BuildServiceProvider to panic.
	BuildServiceProvider() core.IServiceProvider
}

// AddSingleton is a generic version of IServiceCollection.AddSingleton;
//
// The implementation type 'TImplementationType' must be an implementation of
// the registration type 'TServiceType', otherwise an exception will be thrown.
func AddSingleton[TServiceType any, TImplementationType any](services IServiceCollection) {
	services.AddSingleton(core.TypeOf[TServiceType](), core.TypeOf[TImplementationType]())
}

// AddSingletonByFactory is a generic version of IServiceCollection.AddSingletonByFactory;
//
// The type of value returned by delegation must be an implementation of the
// registration type 'TServiceType', otherwise an exception will be thrown;
func AddSingletonByFactory[TServiceType any](implementationFactory core.F11[core.IServiceProvider, TServiceType], services IServiceCollection) {
	services.AddSingletonByFactory(core.TypeOf[TServiceType](), func(p core.IServiceProvider) any { return implementationFactory(p) })
}

// AddScope is a generic version of IServiceCollection.AddScope;
//
// The implementation type 'TImplementationType' must be an implementation of
// the registration type 'TServiceType', otherwise an exception will be thrown.
func AddScope[TServiceType any, TImplementationType any](services IServiceCollection) {
	services.AddScope(core.TypeOf[TServiceType](), core.TypeOf[TImplementationType]())
}

// AddScopeByFactory is a generic version of IServiceCollection.AddScopeByFactory;
//
// The type of value returned by delegation must be an implementation of the
// registration type 'TServiceType', otherwise an exception will be thrown;
func AddScopeByFactory[TServiceType any](implementationFactory core.F11[core.IServiceProvider, TServiceType], services IServiceCollection) {
	services.AddScopeByFactory(core.TypeOf[TServiceType](), func(p core.IServiceProvider) any { return implementationFactory(p) })
}

// AddTransient is a generic version of IServiceCollection.AddTransient;
//
// The implementation type 'TImplementationType' must be an implementation of
// the registration type 'TServiceType', otherwise an exception will be thrown.
func AddTransient[TServiceType any, TImplementationType any](services IServiceCollection) {
	services.AddTransient(core.TypeOf[TServiceType](), core.TypeOf[TImplementationType]())
}

// AddTransientByFactory is a generic version of IServiceCollection.AddTransientByFactory;
//
// The type of value returned by delegation must be an implementation of the
// registration type 'TServiceType', otherwise an exception will be thrown;
func AddTransientByFactory[TServiceType any](implementationFactory core.F11[core.IServiceProvider, TServiceType], services IServiceCollection) {
	services.AddTransientByFactory(core.TypeOf[TServiceType](), func(p core.IServiceProvider) any { return implementationFactory(p) })
}

// AddRuntime is the generic version of IServiceCollection.AddRuntime.
//
// The type argument is a concrete registration token. Use a closed generic
// type such as *GenericService[any] as a token when other closed types with the
// same generic definition should be created at runtime. Interfaces, pointers
// to interfaces, container-reserved types, and slice types are rejected during
// registration.
func AddRuntime[TServiceType any](services IServiceCollection, lifetime int) {
	services.AddRuntime(core.TypeOf[TServiceType](), lifetime)
}
