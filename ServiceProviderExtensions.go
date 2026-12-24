// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ginject

import _ "unsafe"

import (
	"fmt"

	"github.com/go-netcore/core"
)

type AnyFactory func(core.IServiceProvider, ...any) any

//go:linkname createInstance
func createInstance(services core.IServiceProvider, typ core.Type, args ...any) any

// CreateInstance create instances of any type with the service provider;
//
// 'typ' is target type;
//
// 'args' is part of arguments in the constructor parameter list of the
// target type, and is parameters that cannot be provided by the service
// provider.
func CreateInstance[T any](services core.IServiceProvider, args ...any) T {
	return createInstance(services, core.TypeOf[T](), args...).(T)
}

// CreateFactory returns a delegation for create the instance of specified
// type.
func CreateFactory(typ core.Type) AnyFactory {
	return func(ip core.IServiceProvider, args ...any) any {
		return createInstance(ip, typ, args...)
	}
}

// GetService get a service instance of 'TService' type.
func GetService[TService any](serviceProvider core.IServiceProvider) (TService, bool) {
	if serviceProvider == nil {
		panic("service provider is nil pointer")
	}
	var typ TService
	result := serviceProvider.GetService(core.TypeOf[TService]())
	if result != nil {
		s, o := result.(TService)
		return s, o
	} else {
		return typ, false
	}
}

// GetRequiredService get a service instance of 'TService' type
// and throw an exception if the service instance cannot be resolved.
func GetRequiredService[TService any](serviceProvider core.IServiceProvider) TService {
	if serviceProvider == nil {
		panic("service provider is nil")
	}
	typ := core.TypeOf[TService]()
	result := serviceProvider.GetService(typ)
	if result == nil {
		panic("get required service [" + typ.FullName() + "] failed")
	}
	return result.(TService)
}

// GetServices get a collection of service instances of 'TService' type.
func GetServices[TService any](serviceProvider core.IServiceProvider) []TService {
	if serviceProvider == nil {
		panic("service provider is nil")
	}
	objs := serviceProvider.GetService(core.TypeOf[[]TService]())
	if objs == nil {
		return []TService{}
	}
	if typed, ok := objs.([]TService); ok {
		return typed
	}
	array, ok := objs.([]any)
	if !ok {
		panic(fmt.Sprintf("resolved service collection has unexpected type %T", objs))
	}
	services := make([]TService, 0, len(array))
	for _, obj := range array {
		service, ok := obj.(TService)
		if !ok {
			panic(fmt.Sprintf("resolved service element has unexpected type %T", obj))
		}
		services = append(services, service)
	}
	return services
}
