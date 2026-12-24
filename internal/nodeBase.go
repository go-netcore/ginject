// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* IVisitNode
//*
//* Create by 18lii 2022-3-12
//*
//* visitor node context interface, all categories of visitor node
//* contexts can inherit this class using decorator patterns and
//* implement this interface.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type IVisitNode interface {
	ServiceType() core.Type
	ImplementationType() core.Type
	ImplementationFactory() core.F11[core.IServiceProvider, any]
	Kind() nodeKind
	Cache() *nodeLocation
}

type nodeBase struct {
	core.Object[*nodeBase]
	IVisitNode                /* 接口继承，模拟抽象类 */
	serviceType core.Type     /* DI服务的注册类型信息 */
	cache       *nodeLocation /* 传递用服务缓存，内含生命周期信息 */
	kind        nodeKind      /* 访问节点类别枚举 */
}

func (t *nodeBase) Ctor() {}

func (t *nodeBase) Ctor_(serviceType core.Type, cache *nodeLocation, kind nodeKind) {
	t.serviceType = serviceType
	t.cache = cache
	t.kind = kind
}
