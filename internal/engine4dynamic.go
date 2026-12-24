// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* Engine4Dynamic
//*
//* Create by 18lii 2022-3-22
//*
//* DI services provide a container dynamic resolution engine that
//* compiles visitor nodes into resolver closure graphs.
//* Implementation of the IServiceProvider interface, a subclass
//* of _ServiceProviderEngine.
//***************************************************************************

import "github.com/go-netcore/core/collection"

type Engine4Dynamic struct {
	serviceProviderEngine
	_compiler *dynamicCompiler
}

func (t *Engine4Dynamic) Ctor() {}

func (t *Engine4Dynamic) Ctor_(descriptors collection.IList[*ServiceDescriptor], callback IEngineCallback) {
	t.serviceProviderEngine.Ctor(descriptors, callback)
	t._compiler = newDynamicCompiler(&t.serviceProviderEngine)
	t.IEngineBase = t
}

// RealizedService is service parsing method, which parses the requested
// service based on the compiled resolver closure graph.
func (t *Engine4Dynamic) RealizedService(context IVisitNode) func(*engine4scope, *resolutionState) any {
	resolver := t._compiler.compile(context)
	return func(scope *engine4scope, state *resolutionState) any {
		if state == nil {
			state = newResolutionState(scope.Engine.WaitGraph.newAttempt())
		}
		return resolver(scope, state)
	}
}
