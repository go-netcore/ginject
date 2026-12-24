// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeKind
//*
//* Create by 18lii 2021-3-21
//*
//* Enumeration constant of visitor nodes
//*
//***************************************************************************

type nodeKind int

const (
	Instance nodeKind = iota
	Constructor
	Slice
	ServiceProvider
	ServiceScopeFactory
	Factory
)
