// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeCtor
//*
//* Create by 18lii 2021-3-23
//*
//* The context used by the constructor type visitor node, the
//* implementation class of the nodeBase abstract class.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type nodeCtor struct {
	nodeBase                         /* 继承抽象类 */
	implementationType core.Type     /* 实现类型信息 */
	ctorInfo           core.CtorInfo /* 构造信息 */
	parameterNodes     []IVisitNode  /* 构造参数访问节点上下文 */
}

func (t *nodeCtor) Ctor(serviceType core.Type, implementationType core.Type, cache *nodeLocation) {
	t.nodeBase.Ctor_(serviceType, cache, Constructor)
	t.implementationType = implementationType
	t.parameterNodes = []IVisitNode{}
}

func (t *nodeCtor) Ctor_(serviceType core.Type, cache *nodeLocation, ctor core.CtorInfo) {
	t.Ctor(serviceType, ctor.ReferenceType(), cache)
	t.ctorInfo = ctor
}

func (t *nodeCtor) Ctor__(serviceType core.Type, cache *nodeLocation, info core.CtorInfo, args []IVisitNode) {
	t.Ctor_(serviceType, cache, info)
	t.parameterNodes = args
}

func (t *nodeCtor) ServiceType() core.Type                                      { return t.serviceType }
func (t *nodeCtor) ImplementationType() core.Type                               { return t.implementationType }
func (t *nodeCtor) ImplementationFactory() core.F11[core.IServiceProvider, any] { return nil }
func (t *nodeCtor) Constructor() core.CtorInfo                                  { return t.ctorInfo }
func (t *nodeCtor) ParameterNodes() []IVisitNode                                { return t.parameterNodes }
func (t *nodeCtor) Kind() nodeKind                                              { return t.kind }
func (t *nodeCtor) Cache() *nodeLocation                                        { return t.cache }
