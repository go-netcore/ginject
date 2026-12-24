// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* serviceProviderEngine
//*
//* Create by 18lii 2022-3-11
//*
//* Abstract class for DI service instance provider engine, implement
//* the IServiceProvider.
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

var __scope_factory_type = core.TypeOf[core.IServiceScopeFactory]()

type serviceProviderEngine struct {
	IEngineBase                                                                                       /* 接口继承，以实现抽象定义，此接口的方法由子类实现 */
	_callback        IEngineCallback                                                                  /* 私有属性：服务提供引擎回调类实例 */
	_createAccessor  func(core.Type) func(*engine4scope, *resolutionState) any                        /* 私有属性：访问器委托 */
	RealizedServices *generic.ConcurrentDictionary[uint32, func(*engine4scope, *resolutionState) any] /* 公共属性：服务实例集合 */
	Root             *engine4scope                                                                    /* 公共属性：服务提供引擎根实例 */
	NodeBuilder      *nodeBuilder                                                                     /* 服务解析上下文工厂 */
	WaitGraph        *resolutionWaitGraph                                                             /* 跨 goroutine 解析等待图 */
}

func (t *serviceProviderEngine) Ctor(serviceDescriptors collection.IList[*ServiceDescriptor], callback IEngineCallback) {
	t._callback = callback                                                                                  /* 初始化私有属性：服务提供程序回调 */
	t.RealizedServices = &generic.ConcurrentDictionary[uint32, func(*engine4scope, *resolutionState) any]{} /* 初始化公共属性：DI服务字典 */
	t.WaitGraph = core.New[*resolutionWaitGraph]()                                                          /* 初始化跨 goroutine 解析等待图 */
	t.Root = core.New[*engine4scope](t)                                                                     /* 初始化公共属性：根提供程序 */
	t._createAccessor = t.CreateServiceAccessor                                                             /* 初始化私有属性：DI服务访问委托 */
	t.NodeBuilder = core.New[*nodeBuilder](serviceDescriptors)                                              /* 初始化公共属性：访问者上下文创建工厂 */
	t.NodeBuilder.Ctor_(serviceDescriptors)
	p := core.New[*nodeServiceProvider]()
	t.NodeBuilder.Add(p.ServiceType(), p)                  /* 添加至访问者上下文工厂 */
	f := core.New[*nodeScopeFactory](__scope_factory_type) /* 创建ServiceScopeFactory访问者上下文工厂 */
	t.NodeBuilder.Add(f.ServiceType(), f)                  /* 添加至访问者上下文工厂 */
}

// RootScope _IServiceProviderEngineCallback接口实现，因接口无法定义属性的原因，此处以方法代替属性使用
func (t *serviceProviderEngine) RootScope() core.IServiceScope { return t.Root }

func (t *serviceProviderEngine) CreateScope() core.IServiceScope {
	if t.Root != nil && t.Root.isDispose() {
		panic("service provider is closed")
	}
	scope := &engine4scope{}
	scope.Ctor_(t)
	return scope
}

// CreateServiceAccessor 创建一个可访问服务还原方法的委托
func (t *serviceProviderEngine) CreateServiceAccessor(serviceType core.Type) func(*engine4scope, *resolutionState) any {
	node := &nodeRelation{}
	node.Ctor()
	context := t.NodeBuilder.GetNode(serviceType, node, 0)
	if context == nil {
		return func(*engine4scope, *resolutionState) any { return nil } /* 访问者上下文创建失败，返回默认委托 */
	}
	t._callback.OnCreate(context)     /* 调用引擎回调类实例的创建校验 */
	return t.RealizedService(context) /* 调用引擎的实例获取方法 */
}

func (t *serviceProviderEngine) GetService(serviceType core.Type) any {
	return t.getService(serviceType, t.Root, nil)
}

func (t *serviceProviderEngine) GetRequiredService(serviceType core.Type) any {
	obj := t.getService(serviceType, t.Root, nil)
	if obj == nil {
		panic("get required service [" + serviceType.FullName() + "] failed")
	}
	return obj
}

func (t *serviceProviderEngine) getService(serviceType core.Type, scope *engine4scope, state *resolutionState) any {
	if serviceType == nil {
		panic("service type cannot be nil")
	}
	if scope == nil || scope.isDispose() || t.Root.isDispose() {
		panic("service provider is closed")
	}
	if state == nil {
		state = newResolutionState(t.WaitGraph.newAttempt())
	}
	delegate, ok := t.RealizedServices.TryGet(serviceType.Guid())
	if !ok {
		delegate, ok = t.RealizedServices.GetOrAdd(serviceType.Guid(), t._createAccessor(serviceType))
	}
	if ok { /* 获取或设置DI服务，返回所请求服务的服务获取委托 */
		t._callback.OnResolve(serviceType, scope) /* 对请求的服务类型进行验证 */
		service := delegate(scope, state)         /* 执行委托，得到容器中的服务实例 */
		if service != nil && !serviceType.IsSlice() && !core.GetType(service).AssignableTo(serviceType) {
			panic("resolved service type [" + core.GetType(service).FullName() + "] is not assignable to requested service type [" + serviceType.FullName() + "]")
		}
		return service
	}
	return nil
}

func (t *serviceProviderEngine) CreateInstance(serviceType core.Type, args ...any) any {
	return __create_instance_by_services(t, serviceType, args...)
}
