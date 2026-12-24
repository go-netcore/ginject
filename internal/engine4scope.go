// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* engine4scope
//*
//* Create by 18lii 2022-3-12
//*
//* Subclass of the service instance provider, used for sub instances with
//* the scope lifetime.
//***************************************************************************

import (
	"github.com/go-netcore/core"
)

type engine4scope struct {
	resolvedServices *resolutionCache
	Engine           *serviceProviderEngine
	tracker          *ServiceTracker
}

var _ core.IDisposable = (*engine4scope)(nil)

func (t *engine4scope) Ctor() {}

func (t *engine4scope) Ctor_(engine *serviceProviderEngine) {
	t.Engine = engine
	t.tracker = &ServiceTracker{seen: make(map[any]struct{})}
	t.resolvedServices = &resolutionCache{}
	t.resolvedServices.CtorInit(engine.WaitGraph, t.tracker)
}

func (t *engine4scope) ServiceProvider() core.IServiceProvider {
	return t
}

func (t *engine4scope) GetService(serviceType core.Type) any {
	return t.Engine.getService(serviceType, t, nil)
}

func (t *engine4scope) GetRequiredService(serviceType core.Type) any {
	obj := t.GetService(serviceType)
	if obj == nil {
		panic("get required service [" + serviceType.FullName() + "] failed")
	}
	return obj
}
func (t *engine4scope) CreateScope() core.IServiceScope {
	if t.isDispose() {
		panic("service scope is closed")
	}
	return t.Engine.CreateScope()
}

func (t *engine4scope) CreateInstance(serviceType core.Type, args ...any) any {
	return __create_instance_by_services(t, serviceType, args...)
}

func (t *engine4scope) isDispose() bool {
	return t == nil || t.tracker == nil || t.tracker.isClosed()
}

// Dispose 释放当前作用域内由容器创建的资源，可重复调用。
func (t *engine4scope) Dispose() {
	if t == nil || t.tracker == nil {
		return
	}
	t.tracker.Dispose()
}
