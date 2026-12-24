// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* IEngineBase
//*
//* Create by 18lii 2022-3-11
//*
//* Basic interface of DI service provider engine, inherited from the
//* IServiceProvider interface, facing visitors.
//*
//***************************************************************************

type IEngineBase interface {
	// RealizedService is visitor entry point, return the
	// instantiation delegation of the requested DI service.
	RealizedService(node IVisitNode) func(*engine4scope, *resolutionState) any
}
