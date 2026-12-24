// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ginject

//***************************************************************************
//* ServiceCollection
//*
//* Create by 18lii 2022-3-9
//*
//* Implementation of Registration Container for DI.
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/ginject/internal"
)

type ServiceDescriptor = internal.ServiceDescriptor

// ServiceCollection is an implementation of IServiceCollection, used
// as a contract container for collecting service descriptors.
//
// Service implementation types use methods prefixed with Ctor as constructor
// candidates. The container invokes only the selected satisfiable constructor;
// a parameterless Ctor is not run implicitly before another constructor.
type ServiceCollection struct {
	collection.List[*ServiceDescriptor]
}

func (t *ServiceCollection) Ctor() {
	t.List = collection.List[*ServiceDescriptor]{}
}

func requireServiceType(serviceType core.Type) {
	if serviceType == nil {
		panic("service type cannot be nil")
	}
}

// 私有方法，添加生命周期为transient、scope的服务；
func (t *ServiceCollection) add(serviceType core.Type, implementationType core.Type, lifetime int) {
	requireServiceType(serviceType)
	if implementationType == nil {
		panic("implementation type cannot be nil")
	}
	if lifetime < 0 || lifetime > 2 {
		panic("Invalid service lifetime, Can only be 0, 1, or 2, e.g. 'ginject.Singleton'")
	}
	s := &ServiceDescriptor{}
	s.Ctor_(serviceType, implementationType, lifetime)
	t.Add(s)
}

// 私有方法，添加实现类型为委托的服务
func (t *ServiceCollection) addFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any], lifetime int) {
	requireServiceType(serviceType)
	if implementationFactory == nil {
		panic("implementation factory cannot be nil")
	}
	if lifetime < 0 || lifetime > 2 {
		panic("Invalid service lifetime, Can only be 0, 1, or 2, e.g. 'ginject.Singleton'")
	}
	s := &ServiceDescriptor{}
	s.Ctor__(serviceType, implementationFactory, lifetime)
	t.Add(s)
}

// Clone a new instance same to current.
func (t *ServiceCollection) Clone() IServiceCollection {
	clone := &ServiceCollection{}
	clone.Ctor()
	t.List.ForEach(func(_ int, v *ServiceDescriptor) {
		descriptor := *v
		clone.List.Add(&descriptor)
	})
	return clone
}

// AddSingleton registers a singleton service to the dependency injection
// container, and the implementation type must be a concrete implementation
// of the service type, otherwise an exception will be thrown;
//
// Services registered with this method always return the same instance on
// every resolution request.
func (t *ServiceCollection) AddSingleton(serviceType core.Type, implementationType core.Type) {
	t.add(serviceType, implementationType, Singleton)
}

// AddsSingletonByInstance registers a singleton service to the dependency
// injection container, and the implementation instance must be a concrete
// implementation of the service type, otherwise an exception will be thrown;
//
// Services registered with this method always return the same instance on
// every resolution request.
func (t *ServiceCollection) AddsSingletonByInstance(serviceType core.Type, implementationInstance any) {
	requireServiceType(serviceType)
	if implementationInstance == nil {
		panic("implementation instance cannot be nil")
	}
	s := &ServiceDescriptor{}
	s.SingletonByInstance(serviceType, implementationInstance)
	t.Add(s)
}

// AddSingletonByFactory registers a singleton service to the dependency
// injection container using a factory delegate. The factory delegate must
// return an instance that is a concrete implementation of the specified
// service type; otherwise an exception will be thrown. The service instance
// is lazily instantiated at runtime when the factory delegate is first invoked.
//
// Services registered with this method always return the same instance on
// every resolution request.
func (t *ServiceCollection) AddSingletonByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any]) {
	t.addFactory(serviceType, implementationFactory, Singleton)
}

// AddScope registers a scope service to the dependency injection container,
// and the implementation type must be a concrete implementation of the service
// type, otherwise an exception will be thrown;
//
// Services registered with this method always return the same instance on
// every resolution request within the same IServiceScope instance.
func (t *ServiceCollection) AddScope(serviceType core.Type, implementationType core.Type) {
	t.add(serviceType, implementationType, Scope)
}

// AddScopeByFactory registers a scope service to the dependency injection
// container using a factory delegate. The factory delegate must return an
// instance that is a concrete implementation of the specified service type;
// otherwise an exception will be thrown. The service instance is lazily
// instantiated at runtime when the factory delegate is first invoked.
//
// Services registered with this method always return the same instance on
// every resolution request within the same IServiceScope instance.
func (t *ServiceCollection) AddScopeByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any]) {
	t.addFactory(serviceType, implementationFactory, Scope)
}

// AddTransient registers a transient service to the dependency injection
// container, and the implementation type must be a concrete implementation
// of the service type; otherwise an exception will be thrown;
//
// Services registered with this method always return the new instance on
// every resolution request.
func (t *ServiceCollection) AddTransient(serviceType core.Type, implementationType core.Type) {
	t.add(serviceType, implementationType, Transient)
}

// AddTransientByFactory registers a transient service to the dependency
// injection container using a factory delegate. The factory delegate must
// return an instance that is a concrete implementation of the specified
// service type; otherwise an exception will be thrown.
//
// Services registered with this method always return the new instance on
// every resolution request.
func (t *ServiceCollection) AddTransientByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any]) {
	t.addFactory(serviceType, implementationFactory, Transient)
}

// AddRuntime registers a runtime construction rule for a concrete service
// type. The registered type may be a closed generic type used as a generic
// definition token; when a different closed type with the same generic
// definition is resolved, the container creates the requested type through
// IServiceProvider.CreateInstance and caches it according to the lifetime.
//
// Explicit registrations always take precedence over runtime rules. Runtime
// rules affect singular GetService resolution only and do not add entries to
// GetServices. Registration rejects nil types, interfaces (including pointers
// to interfaces), container-reserved types, and slice types, which are reserved
// for GetServices.
func (t *ServiceCollection) AddRuntime(serviceType core.Type, lifetime int) {
	internal.ValidateRuntimeServiceType(serviceType)
	if lifetime < Singleton || lifetime > Transient {
		panic("Invalid runtime service lifetime, Can only be 0, 1, or 2, e.g. 'ginject.Singleton'")
	}
	s := &ServiceDescriptor{}
	s.CtorRuntime(serviceType, lifetime)
	t.Add(s)
}

func (t *ServiceCollection) hasDescriptor(serviceType core.Type, runtime bool) bool {
	return t.Any(func(d *ServiceDescriptor) bool {
		return d.IsRuntime() == runtime && d.ServiceType().Equals(serviceType)
	})
}

func (t *ServiceCollection) hasRegistration(serviceType core.Type) bool {
	return t.hasDescriptor(serviceType, false)
}

// TryAdd attempts to register a service with the dependency injection
// container. If a service of the specified type is already registered,
// the container retains the original registration; otherwise, it adds
// the new service with the provided implementation.
func (t *ServiceCollection) TryAdd(serviceType core.Type, implementationType core.Type, lifeTime int) {
	requireServiceType(serviceType)
	if !t.hasRegistration(serviceType) {
		t.add(serviceType, implementationType, lifeTime)
	}
}

// TryAddByFactory attempts to register a service with the dependency
// injection container. If a service of the specified type is already
// registered, the container retains the original registration; otherwise,
// it adds the new service with the provided implementation.
func (t *ServiceCollection) TryAddByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any], lifeTime int) {
	requireServiceType(serviceType)
	if !t.hasRegistration(serviceType) {
		t.addFactory(serviceType, implementationFactory, lifeTime)
	}
}

// TryAddByServiceDescriptor attempts to register a service with the
// dependency injection container by a descriptor. If a service type
// of the descriptor is already registered, the container retains the
// original registration; otherwise, it adds the new service with the
// descriptor.
func (t *ServiceCollection) TryAddByServiceDescriptor(descriptor *ServiceDescriptor) {
	if descriptor == nil {
		panic("service descriptor cannot be nil")
	}
	requireServiceType(descriptor.ServiceType())
	if !t.hasDescriptor(descriptor.ServiceType(), descriptor.IsRuntime()) {
		added := *descriptor
		t.Add(&added)
	}
}

// Replace an existing service registration of the specified type in the
// dependency injection container. If the service type does not exist in
// the container, it will register the service with the provided implementation.
func (t *ServiceCollection) Replace(serviceType core.Type, implementationType core.Type, lifeTime int) {
	requireServiceType(serviceType)
	if implementationType == nil {
		panic("implementation type cannot be nil")
	}
	if t.hasRegistration(serviceType) {
		t.Where(func(i *ServiceDescriptor) bool {
			return !i.IsRuntime() && i.ServiceType().Equals(serviceType)
		}).ForEach(func(_ int, item *ServiceDescriptor) {
			item.Ctor_(serviceType, implementationType, lifeTime)
		})
	} else {
		t.add(serviceType, implementationType, lifeTime)
	}
}

// ReplaceByFactory replaces an existing service registration of the specified
// type in the dependency injection container. If the service type does not
// exist in the container, it will register the new service with the provided
// implementation.
func (t *ServiceCollection) ReplaceByFactory(serviceType core.Type, implementationFactory core.F11[core.IServiceProvider, any], lifeTime int) {
	requireServiceType(serviceType)
	if implementationFactory == nil {
		panic("implementation factory cannot be nil")
	}
	if t.hasRegistration(serviceType) {
		t.Where(func(i *ServiceDescriptor) bool {
			return !i.IsRuntime() && i.ServiceType().Equals(serviceType)
		}).ForEach(func(_ int, item *ServiceDescriptor) {
			item.Ctor__(serviceType, implementationFactory, lifeTime)
		})
	} else {
		t.addFactory(serviceType, implementationFactory, lifeTime)
	}
}

// ReplaceByServiceDescriptor replaces an existing service registration
// with the dependency injection container by a descriptor. If the service
// type does not exist in the container, it will register the service with
// the provided descriptor.
func (t *ServiceCollection) ReplaceByServiceDescriptor(descriptor *ServiceDescriptor) {
	if descriptor == nil {
		panic("service descriptor cannot be nil")
	}
	requireServiceType(descriptor.ServiceType())
	runtime := descriptor.IsRuntime()
	if t.hasDescriptor(descriptor.ServiceType(), runtime) {
		t.Where(func(i *ServiceDescriptor) bool {
			return i.IsRuntime() == runtime && i.ServiceType().Equals(descriptor.ServiceType())
		}).ForEach(func(_ int, item *ServiceDescriptor) {
			switch {
			case runtime:
				item.CtorRuntime(descriptor.ServiceType(), descriptor.Lifetime())
			case descriptor.ImplementationInstance() != nil:
				item.SingletonByInstance(descriptor.ServiceType(), descriptor.ImplementationInstance())
			case descriptor.ImplementationFactory() != nil:
				item.Ctor__(descriptor.ServiceType(), descriptor.ImplementationFactory(), descriptor.Lifetime())
			case descriptor.ImplementationType() != nil:
				item.Ctor_(descriptor.ServiceType(), descriptor.ImplementationType(), descriptor.Lifetime())
			default:
				panic("invalid service descriptor")
			}
		})
	} else {
		added := *descriptor
		t.Add(&added)
	}
}

// BuildServiceProvider builds the dependency injection container after
// all services are registered. The provider snapshots the current
// registrations, so later collection mutations do not affect it.
// core.IServiceProvider and core.IServiceScopeFactory are reserved container
// services; an explicit registration for either type causes a panic.
func (t *ServiceCollection) BuildServiceProvider() core.IServiceProvider {
	return core.New[*internal.DefaultServiceProvider](t)
}
