// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* Implementation of IServiceProvider
//*
//* Create by 18lii 2022-2-18
//*
//* DI service container class, used to get service instances of
//* specified registration types; This class is an implementation
//* class of the IService Provider interface, which also implements
//* the IEngineCallback interface;
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type DefaultServiceProvider struct {
	_validator *NodeValidator
	_engine    IEngine
}

var _ core.IDisposable = (*DefaultServiceProvider)(nil)

func (t *DefaultServiceProvider) Ctor() {}

func (t *DefaultServiceProvider) Ctor_(descriptors collection.IList[*ServiceDescriptor]) {
	t._validator = core.New[*NodeValidator]()
	t._engine = core.New[*Engine4Dynamic](descriptors, t)
}
func (t *DefaultServiceProvider) GetService(serviceType core.Type) any {
	return t._engine.GetService(serviceType)
}
func (t *DefaultServiceProvider) GetRequiredService(serviceType core.Type) any {
	obj := t._engine.GetService(serviceType)
	if obj == nil {
		panic("get required service [" + serviceType.FullName() + "] failed")
	}
	return obj
}
func (t *DefaultServiceProvider) OnCreate(context IVisitNode) {
	t._validator.ValidateNode(context)
}
func (t *DefaultServiceProvider) OnResolve(serviceType core.Type, scope core.IServiceScope) {
	t._validator.ValidateResolution(serviceType, scope, t._engine.RootScope())
}
func (t *DefaultServiceProvider) CreateScope() core.IServiceScope {
	typ := core.TypeOf[core.IServiceScopeFactory]()
	result := t.GetService(typ)
	if result == nil {
		panic("get required service [" + typ.FullName() + "] failed")
	}
	return result.(core.IServiceScopeFactory).CreateScope()
}

func (t *DefaultServiceProvider) CreateInstance(serviceType core.Type, args ...any) any {
	return __create_instance_by_services(t, serviceType, args...)
}

func (t *DefaultServiceProvider) Dispose() {
	if t == nil || t._engine == nil {
		return
	}
	rootScope := t._engine.RootScope()
	if rootScope == nil {
		return
	}
	if disposable, ok := rootScope.(core.IDisposable); ok {
		disposable.Dispose()
	}
}
