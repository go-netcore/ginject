// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* IEngine
//*
//* Create by 18lii 2022-3-11
//*
//* Basic interface of DI service provider engine.
//* Inherited from IService Provider interface, oriented towards
//* ServiceProvider.
//*
//***************************************************************************

import "github.com/go-netcore/core"

type IEngine interface {
	core.IServiceProvider
	RootScope() core.IServiceScope
}
