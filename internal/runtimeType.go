// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"reflect"

	"github.com/go-netcore/core"
)

// ValidateRuntimeServiceType 校验注册类型是否能被CreateInstace创建
func ValidateRuntimeServiceType(serviceType core.Type) {
	if serviceType == nil {
		panic("service type cannot be nil")
	}
	if isReservedServiceType(serviceType) {
		panic("service type [" + serviceType.FullName() + "] is reserved by the container and cannot be registered")
	}
	reflectionType := serviceType.ReflectionReference()
	if reflectionType == nil || !canCreateByReflection(reflectionType) || serviceType.IsInterface() {
		panic("runtime service type [" + serviceType.FullName() + "] must be a concrete type creatable by IServiceProvider.CreateInstance")
	}
	declaringType := serviceType.DeclaringReference()
	if declaringType != nil && !canCreateByReflection(declaringType) {
		panic("runtime service type [" + serviceType.FullName() + "] must be a concrete type creatable by IServiceProvider.CreateInstance")
	}
	if serviceType.IsSlice() {
		panic("runtime service type [" + serviceType.FullName() + "] cannot be a slice type; slices are reserved for GetServices")
	}
}

// canCreateByReflection 判断反射能否为类型产生有效实例。
// CreateInstance 会先通过 reflect.New 构造零值；只有最终指向接口的类型无法得到有效实例。
func canCreateByReflection(typ reflect.Type) bool {
	if typ == nil {
		return false
	}
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
		if typ == nil {
			return false
		}
	}
	return typ.Kind() != reflect.Interface
}
