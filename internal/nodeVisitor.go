// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* INodeVisitor & NodeVisitor
//*
//* Create by 18lii 2022-2-17
//*
//* Abstract definition and implementation of node-visitor.
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection/generic"
)

type INodeVisitor[TArg any, TResult any] interface {
	Visit(IVisitNode, TArg) TResult /* 随便*/
	VisitKind(IVisitNode, TArg) TResult
	VisitInstance(IVisitNode, TArg) TResult
	VisitConstructor(IVisitNode, TArg) TResult
	VisitSlice(IVisitNode, TArg) TResult
	VisitServiceProvider(IVisitNode, TArg) TResult
	VisitScopeFactory(IVisitNode, TArg) TResult
	VisitFactory(IVisitNode, TArg) TResult
}

type NodeVisitor[TArg any, TResult any] struct {
	INodeVisitor[TArg, TResult]
	_locationHandler *generic.ConcurrentDictionary[int, core.F21[IVisitNode, TArg, TResult]]      /* 节点路由，位置 */
	_kindHandler     *generic.ConcurrentDictionary[nodeKind, core.F21[IVisitNode, TArg, TResult]] /* 节点路由，类别 */
}

func (t *NodeVisitor[TArg, TResult]) Ctor() {
	t._locationHandler = &generic.ConcurrentDictionary[int, core.F21[IVisitNode, TArg, TResult]]{}
	t._kindHandler = &generic.ConcurrentDictionary[nodeKind, core.F21[IVisitNode, TArg, TResult]]{}
}

// Visit
// 访问者对象的入口方法；
// 参数node为节点信息，参数context为解析上下文
func (t *NodeVisitor[TArg, TResult]) Visit(node IVisitNode, context TArg) TResult {
	if fn, ok := t._locationHandler.TryGet(node.Cache().Location); ok {
		return fn(node, context)
	}
	panic("invalid resolve site location")
}

// VisitKind 按节点类型访问，访问子容器的方法；
func (t *NodeVisitor[TArg, TResult]) VisitKind(node IVisitNode, context TArg) TResult {
	if fn, ok := t._kindHandler.TryGet(node.Kind()); ok {
		return fn(node, context)
	}
	panic("invalid resolve site kind")
}

// VisitTransient 瞬时服务对象访问方法
func (t *NodeVisitor[TArg, TResult]) VisitTransient(node IVisitNode, context TArg) TResult {
	return t.VisitKind(node, context)
}

// VisitNone 缓存访问
func (t *NodeVisitor[TArg, TResult]) VisitNone(node IVisitNode, context TArg) TResult {
	return t.VisitKind(node, context)
}
