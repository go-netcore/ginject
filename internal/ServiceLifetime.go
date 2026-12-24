// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//*  Enumeration of DI lifetime
//*
//* Create by 18lii 2022-3-9
//*
//* Define kind of 4 enumerations for DI services:
//* Singleton: only provide same instances at any time
//* Scope: provide a singleton in the same request
//* Transient: only provide new instances at any time
//* None: others, such as requests of type IServiceProvider, etc
//***************************************************************************

const (
	/*Singleton represents only provide same instances at any time. */
	Singleton = iota
	/*Scope represents provide a singleton in the same request. */
	Scope
	/*Transient represents only provide new instances at any time. */
	Transient
	/*None represents the others, such as requests of type IServiceProvider, etc. */
	None
)
