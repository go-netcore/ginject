// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeFactory
//*
//* Create by 18lii 2021-3-23
//*
//* The context used by the factory type visitor node, the
//* implementation class of the nodeBase abstract class.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type nodeFactory struct {
	nodeBase
	factory core.F11[core.IServiceProvider, any]
}

func (t *nodeFactory) Ctor() {}

func (t *nodeFactory) Ctor_(
	serviceType core.Type,
	factory core.F11[core.IServiceProvider, any],
	cache *nodeLocation,
	kind nodeKind) {
	t.nodeBase.Ctor_(serviceType, cache, kind)

	t.factory = factory
}
func (t *nodeFactory) ServiceType() core.Type        { return t.serviceType }
func (t *nodeFactory) ImplementationType() core.Type { return nil }
func (t *nodeFactory) ImplementationFactory() core.F11[core.IServiceProvider, any] {
	return t.factory
}
func (t *nodeFactory) Kind() nodeKind       { return t.kind }
func (t *nodeFactory) Cache() *nodeLocation { return t.cache }
