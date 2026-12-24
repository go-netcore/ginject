// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import _ "unsafe"

import (
	"sort"

	"github.com/go-netcore/core"
)

//go:linkname __create_instance_by_services github.com/go-netcore/ginject.createInstance
func __create_instance_by_services(services core.IServiceProvider, typ core.Type, args ...any) any {
	if services == nil {
		panic("service provider cannot be nil")
	}
	if typ == nil {
		panic("service type cannot be nil")
	}
	instance, ok := createInstanceByServices(services, typ, args, make(map[uint32]bool))
	if !ok {
		panic("cannot create instance of [" + typ.FullName() + "]: no constructor matches the provided and resolved arguments")
	}
	if instance == nil {
		panic("cannot create instance of [" + typ.FullName() + "]: constructor resolved to nil")
	}
	return instance
}

func createInstanceByServices(services core.IServiceProvider, typ core.Type, provided []any, stack map[uint32]bool) (any, bool) {
	if typ == nil {
		return nil, false
	}

	guid := typ.Guid()
	if stack[guid] {
		panic("circular dependency while creating instance of [" + typ.FullName() + "]")
	}
	stack[guid] = true
	defer delete(stack, guid)

	constructors := typ.GetConstructors()
	sort.SliceStable(constructors, func(i, j int) bool {
		return len(constructors[i].GetParameters(true)) > len(constructors[j].GetParameters(true))
	})
	if len(constructors) == 0 {
		return typ.CreateInstance(), true
	}

	for _, constructor := range constructors {
		values, ok := resolveConstructorArgs(services, constructor.GetParameters(true), provided, stack)
		if !ok {
			continue
		}
		return typ.CreateInstance(values...), true
	}
	return nil, false
}

func resolveConstructorArgs(services core.IServiceProvider, parameters []core.ParameterInfo, provided []any, stack map[uint32]bool) ([]any, bool) {
	if len(provided) > len(parameters) {
		return nil, false
	}

	values := make([]any, len(parameters))
	assigned := make([]bool, len(parameters))
	providedIndex := 0

	for i, parameter := range parameters {
		if providedIndex >= len(provided) {
			break
		}
		arg := provided[providedIndex]
		if arg == nil {
			return nil, false
		}
		if core.GetType(arg).AssignableTo(parameter.ParameterType()) {
			values[i] = arg
			assigned[i] = true
			providedIndex++
		}
	}
	if providedIndex != len(provided) {
		return nil, false
	}

	for i, parameter := range parameters {
		if assigned[i] {
			continue
		}
		value := services.GetService(parameter.ParameterType())
		if value == nil {
			var ok bool
			value, ok = createInstanceByServices(services, parameter.ParameterType(), nil, stack)
			if !ok {
				return nil, false
			}
		}
		if value == nil || !core.GetType(value).AssignableTo(parameter.ParameterType()) {
			return nil, false
		}
		values[i] = value
	}
	return values, true
}
