// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* ServiceDescriptor
//*
//* Create by 18lii 2022-3-10
//*
//* Description class of DI services,
//***************************************************************************

import "github.com/go-netcore/core"

// ServiceDescriptor describe the contract information for DI services.
type ServiceDescriptor struct {
	core.Object[*ServiceDescriptor]
	_serviceType            core.Type                       /* 只读属性，注册类型 */
	_implementationType     core.Type                       /* 只读属性，实现类型 */
	_implementationInstance any                             /* 只读属性，实现类型实例，单例使用 */
	_lifetime               int                             /* 只读属性，生命周期 */
	_implementationFactory  func(core.IServiceProvider) any /* 只读属性，实现工厂，此版本暂不使用 */
	_runtime                bool                            /* 只读属性，是否为运行时构造规则 */
}

func (t *ServiceDescriptor) CompareTo(target *ServiceDescriptor) int {
	return t._serviceType.CompareTo(target._serviceType)
}

func (t *ServiceDescriptor) Ctor() {}

func (t *ServiceDescriptor) __Ctor(serviceType core.Type, lifetime int) {
	if lifetime < 0 || lifetime > 2 {
		panic("invalid service lifetime, Can only be 0(ginject.Singleton), 1(ginject.), or 2'ginject.Singleton'")
	}
	t._serviceType = serviceType
	t._lifetime = lifetime
	t._implementationType = nil
	t._implementationInstance = nil
	t._implementationFactory = nil
	t._runtime = false
}

func (t *ServiceDescriptor) Ctor_(serviceType core.Type, implementationType core.Type, lifetime int) {
	t.__Ctor(serviceType, lifetime)
	t._implementationType = implementationType
}

func (t *ServiceDescriptor) Ctor__(serviceType core.Type, implementationFactory func(core.IServiceProvider) any, lifetime int) {
	t.__Ctor(serviceType, lifetime)
	t._implementationFactory = implementationFactory
}

// CtorRuntime initializes the descriptor as a runtime construction rule.
func (t *ServiceDescriptor) CtorRuntime(serviceType core.Type, lifetime int) {
	t.__Ctor(serviceType, lifetime)
	t._runtime = true
}

func (t *ServiceDescriptor) ServiceType() core.Type        { return t._serviceType }
func (t *ServiceDescriptor) ImplementationType() core.Type { return t._implementationType }
func (t *ServiceDescriptor) ImplementationInstance() any   { return t._implementationInstance }
func (t *ServiceDescriptor) Lifetime() int                 { return t._lifetime }
func (t *ServiceDescriptor) ImplementationFactory() func(core.IServiceProvider) any {
	return t._implementationFactory
}

// IsRuntime reports whether the descriptor is a runtime construction rule.
func (t *ServiceDescriptor) IsRuntime() bool { return t._runtime }

func (t *ServiceDescriptor) Singleton(serviceType core.Type, implementationType core.Type) *ServiceDescriptor {
	t.Ctor_(serviceType, implementationType, Singleton)
	return t
}

func (t *ServiceDescriptor) SingletonByInstance(serviceType core.Type, implementationInstance any) *ServiceDescriptor {
	t.__Ctor(serviceType, Singleton)
	t._implementationInstance = implementationInstance
	return t
}

func (t *ServiceDescriptor) SingletonByFactory(serviceType core.Type, factory func(services core.IServiceProvider) any) *ServiceDescriptor {
	t.Ctor__(serviceType, factory, Singleton)
	return t
}

func (t *ServiceDescriptor) Transient(serviceType core.Type, implementationType core.Type) *ServiceDescriptor {
	t.Ctor_(serviceType, implementationType, 2)
	return t
}

func (t *ServiceDescriptor) TransientByFactory(serviceType core.Type, factory func(services core.IServiceProvider) any) *ServiceDescriptor {
	t.Ctor__(serviceType, factory, Transient)
	return t
}

func (t *ServiceDescriptor) Scoped(serviceType core.Type, implementationType core.Type) *ServiceDescriptor {
	t.Ctor_(serviceType, implementationType, Scope)
	return t
}

func (t *ServiceDescriptor) ScopedByFactory(serviceType core.Type, factory func(services core.IServiceProvider) any) *ServiceDescriptor {
	t.Ctor__(serviceType, factory, Scope)
	return t
}
