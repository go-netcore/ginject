// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeInstance
//*
//* Create by 18lii 2021-3-23
//*
//* The context used by the instance type visitor node, the
//* implementation class of the nodeBase abstract class.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type nodeInstance struct {
	nodeBase                         /* 继承，访问点基类 */
	implementationType     core.Type /* 实现类型信息 */
	implementationInstance any
}

func (t *nodeInstance) Ctor() {}

func (t *nodeInstance) Ctor_(serviceType core.Type, instance any, cache *nodeLocation, kind nodeKind) {
	t.nodeBase.Ctor_(serviceType, cache, kind)
	t.implementationType = core.GetType(instance)
	t.implementationInstance = instance
}
func (t *nodeInstance) ServiceType() core.Type                                      { return t.serviceType }
func (t *nodeInstance) ImplementationType() core.Type                               { return t.implementationType }
func (t *nodeInstance) ImplementationInstance() any                                 { return t.implementationInstance }
func (t *nodeInstance) ImplementationFactory() core.F11[core.IServiceProvider, any] { return nil }
func (t *nodeInstance) Kind() nodeKind                                              { return t.kind }
func (t *nodeInstance) Cache() *nodeLocation                                        { return t.cache }
