// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* validState
//*
//* Create by 18lii 2022-3-17
//*
//* Verification class for DI service object (visitor object), Used to
//* parse DI service authentication requested at runtime, inherit and
//* implement the abstract class NodeVisitor.
//*
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection/generic"
)

type validState struct {
	node IVisitNode
}

func (s *validState) Ctor() {
	s.node = nil
}

// NodeValidator 访问者类结构体
type NodeValidator struct {
	NodeVisitor[*validState, core.Type]
	_services *generic.ConcurrentDictionary[uint32, core.Type]
}

// Ctor 构造器，初始化访问者对象
func (t *NodeValidator) Ctor() {
	t.NodeVisitor.Ctor()
	t._services = &generic.ConcurrentDictionary[uint32, core.Type]{}
	/* 类别委托适配 */
	t._kindHandler.TryAdd(Instance, t.VisitInstance)
	t._kindHandler.TryAdd(Constructor, t.VisitConstructor)
	t._kindHandler.TryAdd(Slice, t.VisitSlice)
	t._kindHandler.TryAdd(ServiceProvider, t.VisitServiceProvider)
	t._kindHandler.TryAdd(ServiceScopeFactory, t.VisitScopeFactory)
	t._kindHandler.TryAdd(Factory, t.VisitFactory)
	/* 定位委托适配（生命周期）*/
	t._locationHandler.TryAdd(Singleton, t.VisitSingleton)
	t._locationHandler.TryAdd(Scope, t.VisitScope)
	t._locationHandler.TryAdd(Transient, t.VisitTransient)
	t._locationHandler.TryAdd(None, t.VisitNone)
}
func (t *NodeValidator) ValidateNode(node IVisitNode) {
	scoped := t.Visit(node, &validState{nil})
	if scoped != nil {
		t._services.TryAdd(node.ServiceType().Guid(), scoped)
	}
}

func (t *NodeValidator) ValidateResolution(serviceType core.Type, scope core.IServiceScope, rootScope core.IServiceScope) {
	if scope == rootScope {
		if scopeservice, ok := t._services.TryGet(serviceType.Guid()); ok {
			if serviceType.Equals(scopeservice) {
				panic("cannot resolve scope service [" + serviceType.Name() + "] from root provider")
			}
			panic(
				"cannot resolve scope service [" + serviceType.Name() + "] form root provider, because it requires scope service [" + scopeservice.Name() + "]")
		}
	}
}

// VisitSingleton 单例服务对象验证访问方法
func (t *NodeValidator) VisitSingleton(node IVisitNode, context *validState) core.Type {
	previous := context.node
	context.node = node
	defer func() { context.node = previous }()
	return t.VisitKind(node, context)
}

// VisitScope 区域服务对象验证访问方法
func (t *NodeValidator) VisitScope(node IVisitNode, context *validState) core.Type {
	if _, ok := node.(*nodeScopeFactory); ok {
		return nil
	}
	if context.node != nil {
		panic("cannot consume scope service [" + node.ServiceType().Name() + "] from singleton service [" + context.node.ServiceType().Name() + "]")
	}
	t.VisitKind(node, context)
	return node.ServiceType()
}

// VisitConstructor 服务对象构造验证访问方法
func (t *NodeValidator) VisitConstructor(node IVisitNode, context *validState) core.Type {
	var scoped core.Type
	if v, o := node.(*nodeCtor); o {
		for _, item := range v.ParameterNodes() {
			if itemScoped := t.Visit(item, context); itemScoped != nil && scoped == nil {
				scoped = itemScoped
			}
		}
	}
	return scoped
}

// VisitSlice 服务对象集合验证访问方法
func (t *NodeValidator) VisitSlice(node IVisitNode, context *validState) core.Type {
	var scoped core.Type
	if v, o := node.(*nodeSlice); o {
		for _, v := range v.nodes {
			//if !v.ServiceType().IsInterface() {
			//	panic("service type must be interface when resolve slice services")
			//}
			if itemScoped := t.Visit(v, context); itemScoped != nil && scoped == nil {
				scoped = itemScoped
			}
		}
	}
	return scoped
}

// VisitInstance 实例服务对象验证访问方法
func (t *NodeValidator) VisitInstance(node IVisitNode, r_context *validState) core.Type { return nil }

// VisitServiceProvider 服务提供程序服务对象访问方法
func (t *NodeValidator) VisitServiceProvider(node IVisitNode, context *validState) core.Type {
	return nil
}

// VisitScopeFactory 子容器对象访问方法
func (t *NodeValidator) VisitScopeFactory(node IVisitNode, context *validState) core.Type {
	return nil
}

// VisitFactory 工厂对象访问方法
func (t *NodeValidator) VisitFactory(node IVisitNode, context *validState) core.Type { return nil }
