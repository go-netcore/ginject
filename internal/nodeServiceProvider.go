// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeServiceProvider
//*
//* Create by 18lii 2021-3-24
//*
//* Context used by DI service provider type nodes, implementation
//* class of nodeBase abstract class.
//*
//* One of the special nodes.
//***************************************************************************

import "github.com/go-netcore/core"

type nodeServiceProvider struct {
	nodeBase                     /* 继承，访问点基类 */
	implementationType core.Type /* 实现类型信息 */
}

func (t *nodeServiceProvider) Ctor() {
	typ := core.TypeOf[core.IServiceProvider]()
	t.serviceType = typ
	t.implementationType = typ
	t.cache = &nodeLocation{t.serviceType.Guid(), None}
}
func (t *nodeServiceProvider) ServiceType() core.Type        { return t.serviceType }
func (t *nodeServiceProvider) ImplementationType() core.Type { return t.implementationType }
func (t *nodeServiceProvider) ImplementationFactory() core.F11[core.IServiceProvider, any] {
	return nil
}
func (t *nodeServiceProvider) Kind() nodeKind       { return ServiceProvider }
func (t *nodeServiceProvider) Cache() *nodeLocation { return t.cache }
