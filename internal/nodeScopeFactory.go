// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeScopeFactory
//*
//* Create by 18lii 2021-3-24
//*
//* Context used by scope factory type nodes, implementation of
//* nodeBase abstract class.
//*
//* One of the special nodes
//***************************************************************************

import "github.com/go-netcore/core"

type nodeScopeFactory struct {
	nodeBase
	implementationType core.Type
}

func (t *nodeScopeFactory) Ctor() {}

func (t *nodeScopeFactory) Ctor_(typ core.Type) {
	t.serviceType = typ
	t.implementationType = core.TypeOf[serviceProviderEngine]()
	t.cache = &nodeLocation{t.serviceType.Guid(), None}
}
func (t *nodeScopeFactory) ServiceType() core.Type        { return t.serviceType }
func (t *nodeScopeFactory) ImplementationType() core.Type { return t.implementationType }
func (t *nodeScopeFactory) ImplementationFactory() core.F11[core.IServiceProvider, any] {
	return nil
}
func (t *nodeScopeFactory) Kind() nodeKind       { return ServiceScopeFactory }
func (t *nodeScopeFactory) Cache() *nodeLocation { return t.cache }
