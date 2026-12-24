// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ginject

import "github.com/go-netcore/core"

// DefaultServiceProviderFactory is the default container creates a factory class,
// which is the default implementation of the IServiceProviderFactory interface.
type DefaultServiceProviderFactory struct{}

func (t *DefaultServiceProviderFactory) Ctor() {}

// CreateBuilder create a service container builder.
func (t *DefaultServiceProviderFactory) CreateBuilder(services IServiceCollection) any {
	return services
}

// CreateServiceProvider create a service container
func (t *DefaultServiceProviderFactory) CreateServiceProvider(containerBuilder any) core.IServiceProvider {
	return containerBuilder.(IServiceCollection).BuildServiceProvider()
}
