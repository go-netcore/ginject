// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import "github.com/go-netcore/core"

// resolutionProvider exposes the current scope to a factory while carrying
// the active resolution chain. Recursive factory lookups can then fail fast
// instead of waiting on their own in-flight construction.
type resolutionProvider struct {
	scope *engine4scope
	state *resolutionState
}

func newResolutionProvider(scope *engine4scope, state *resolutionState) *resolutionProvider {
	return &resolutionProvider{scope: scope, state: state}
}

func (t *resolutionProvider) GetService(serviceType core.Type) any {
	return t.scope.Engine.getService(serviceType, t.scope, t.state)
}

func (t *resolutionProvider) GetRequiredService(serviceType core.Type) any {
	service := t.GetService(serviceType)
	if service == nil {
		panic("get required service [" + serviceType.FullName() + "] failed")
	}
	return service
}

func (t *resolutionProvider) CreateScope() core.IServiceScope {
	return t.scope.Engine.CreateScope()
}

func (t *resolutionProvider) CreateInstance(serviceType core.Type, args ...any) any {
	return __create_instance_by_services(t, serviceType, args...)
}
