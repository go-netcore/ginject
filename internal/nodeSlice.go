// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeSlice
//*
//* Create by 18lii 2021-4-6
//*
//* Context used by slice type nodes, implementation class of
//* nodeBase abstract class.
//*
//* One of the special nodes.
//***************************************************************************

import (
	"reflect"

	"github.com/go-netcore/core"
)

type nodeSlice struct {
	nodeBase
	nodes              []IVisitNode
	implementationType core.Type /* 实现类型信息 */
}

func (t *nodeSlice) Ctor() {}

func (t *nodeSlice) Ctor_(serviceType core.Type, nodes []IVisitNode) {
	t.serviceType = serviceType
	t.implementationType = serviceType
	t.cache = &nodeLocation{t.serviceType.Guid(), None}
	t.nodes = nodes
}

func (t *nodeSlice) ServiceType() core.Type                                      { return t.serviceType }
func (t *nodeSlice) ImplementationType() core.Type                               { return t.implementationType }
func (t *nodeSlice) ImplementationFactory() core.F11[core.IServiceProvider, any] { return nil }
func (t *nodeSlice) Nodes() []IVisitNode                                         { return t.nodes }
func (t *nodeSlice) Kind() nodeKind                                              { return Slice }
func (t *nodeSlice) Cache() *nodeLocation                                        { return t.cache }

// buildServiceSlice 按服务切片类型构造强类型切片，供构造器参数与 GetServices 复用。
func buildServiceSlice(serviceType core.Type, values []any) any {
	sliceType := serviceType.ReflectionReference()
	result := reflect.MakeSlice(sliceType, len(values), len(values))
	elementType := sliceType.Elem()
	for i, value := range values {
		if value == nil {
			result.Index(i).Set(reflect.Zero(elementType))
			continue
		}
		item := reflect.ValueOf(value)
		if !item.Type().AssignableTo(elementType) {
			panic("resolved service element type [" + item.Type().String() + "] is not assignable to service collection element type [" + elementType.String() + "]")
		}
		result.Index(i).Set(item)
	}
	return result.Interface()
}
