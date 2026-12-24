// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* IEngineCallback
//*
//* Create by 18lii 2022-3-11
//*
//* DI service provider engine callback class interface, mainly for
//* verification upon creation and upon completion of creation.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type IEngineCallback interface {
	// OnCreate Service instance creation event, used for DI service
	// instance creation operations, to verify the legitimacy of the
	// created service instance.
	OnCreate(IVisitNode)
	// OnResolve Service instance analysis event, used for the operation
	// of DI service instance creation completion, to verify the resolution
	// of the created service instance.
	OnResolve(core.Type, core.IServiceScope)
}
