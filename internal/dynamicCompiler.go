// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"reflect"
	"sync"
)

// compiledResolver 表示已编译的服务节点解析闭包。
type compiledResolver func(*engine4scope, *resolutionState) any

// dynamicCompiler 将访问者节点树编译为闭包解析图。
// provider 的注册快照不可变，因此同一节点在当前 provider 内可以安全复用编译结果。
type dynamicCompiler struct {
	engine *serviceProviderEngine
	cache  sync.Map
}

func newDynamicCompiler(engine *serviceProviderEngine) *dynamicCompiler {
	return &dynamicCompiler{engine: engine}
}

// compile 返回节点的规范解析闭包，并在当前 provider 内缓存编译结果。
func (t *dynamicCompiler) compile(node IVisitNode) compiledResolver {
	if value, ok := t.cache.Load(node); ok {
		return value.(compiledResolver)
	}

	compiled := t.compileNode(node)
	actual, _ := t.cache.LoadOrStore(node, compiled)
	return actual.(compiledResolver)
}

// compileNode 按生命周期和内建节点位置选择编译路径。
func (t *dynamicCompiler) compileNode(node IVisitNode) compiledResolver {
	switch node.Cache().Location {
	case Singleton:
		return t.compileCached(node, true)
	case Scope:
		return t.compileCached(node, false)
	case Transient:
		return t.compileTransient(node)
	case None:
		return t.compileKind(node)
	default:
		panic("invalid resolve site location")
	}
}

// compileCached 编译单例或作用域服务的缓存访问路径。
func (t *dynamicCompiler) compileCached(node IVisitNode, rootOnly bool) compiledResolver {
	cache := node.Cache()
	serviceName := node.ServiceType().FullName()
	owned := node.Kind() != Instance
	inner := t.compileKind(node)

	rootScope := t.engine.Root
	if rootScope == nil || rootScope.resolvedServices == nil {
		panic("invalid service resolution cache")
	}
	rootCache := rootScope.resolvedServices

	if rootOnly {
		return func(_ *engine4scope, state *resolutionState) any {
			if state.Contains(cache) {
				panicCircularResolutionName(serviceName)
			}
			return rootCache.GetOrCreate(cache, serviceName, state.attempt, owned, func() any {
				return inner(rootScope, pushResolutionState(state, cache))
			})
		}
	}

	return func(scope *engine4scope, state *resolutionState) any {
		if state.Contains(cache) {
			panicCircularResolutionName(serviceName)
		}
		cacheOwner := scope
		buildScope := scope
		if scope == rootScope {
			cacheOwner = rootScope
			buildScope = rootScope
		}
		services := cacheOwner.resolvedServices
		if services == nil {
			panic("invalid service resolution cache")
		}
		return services.GetOrCreate(cache, serviceName, state.attempt, owned, func() any {
			return inner(buildScope, pushResolutionState(state, cache))
		})
	}
}

// compileTransient 编译瞬态服务的解析路径。
func (t *dynamicCompiler) compileTransient(node IVisitNode) compiledResolver {
	cache := node.Cache()
	serviceName := node.ServiceType().FullName()
	inner := t.compileKind(node)

	return func(scope *engine4scope, state *resolutionState) any {
		if state.Contains(cache) {
			panicCircularResolutionName(serviceName)
		}
		value := inner(scope, pushResolutionState(state, cache))
		if scope != nil && scope.tracker != nil {
			scope.tracker.Track(value)
		}
		return value
	}
}

// compileKind 按节点类别编译具体实例创建逻辑。
func (t *dynamicCompiler) compileKind(node IVisitNode) compiledResolver {
	switch node.Kind() {
	case Instance:
		instanceNode, ok := node.(*nodeInstance)
		if !ok {
			panic("invalid resolve node when call method 'VistInstance'")
		}
		value := instanceNode.ImplementationInstance()
		return func(*engine4scope, *resolutionState) any {
			return value
		}
	case Factory:
		factory := node.ImplementationFactory()
		return func(scope *engine4scope, state *resolutionState) any {
			return factory(newResolutionProvider(scope, state))
		}
	case Constructor:
		return t.compileConstructor(node)
	case Slice:
		return t.compileSlice(node)
	case ServiceProvider:
		return func(scope *engine4scope, _ *resolutionState) any {
			return scope
		}
	case ServiceScopeFactory:
		return func(scope *engine4scope, _ *resolutionState) any {
			return scope.Engine
		}
	default:
		panic("invalid resolve site kind")
	}
}

// compileConstructor 编译构造器调用路径，预捕获反射类型、构造器和参数解析闭包。
func (t *dynamicCompiler) compileConstructor(node IVisitNode) compiledResolver {
	constructorNode, ok := node.(*nodeCtor)
	if !ok {
		panic("invalid resolve node when call method 'VisitConstructor'")
	}

	implementationType := constructorNode.ImplementationType()
	reflectionType := implementationType.DeclaringReference()
	constructor := constructorNode.Constructor()
	parameterNodes := constructorNode.ParameterNodes()
	parameters := make([]compiledResolver, len(parameterNodes))
	for i, parameterNode := range parameterNodes {
		parameters[i] = t.compile(parameterNode)
	}

	hasConstructor := constructor != nil
	receiverPointer := false
	if hasConstructor {
		receiverPointer = constructor.RuntimeMethodHandle().Type.In(0).Kind() == reflect.Pointer
	}
	resultPointer := implementationType.IsPointer()

	return func(scope *engine4scope, state *resolutionState) any {
		value := reflect.New(reflectionType)
		if !hasConstructor {
			if resultPointer {
				return value.Interface()
			}
			return value.Elem().Interface()
		}

		args := make([]any, len(parameters)+1)
		if receiverPointer {
			args[0] = value.Interface()
		} else {
			args[0] = value.Elem().Interface()
		}
		for i, parameter := range parameters {
			args[i+1] = parameter(scope, state)
		}
		constructor.Invoke(args)
		if resultPointer {
			return value.Interface()
		}
		return value.Elem().Interface()
	}
}

// compileSlice 编译服务集合解析路径，保持注册顺序和子节点生命周期语义。
func (t *dynamicCompiler) compileSlice(node IVisitNode) compiledResolver {
	sliceNode, ok := node.(*nodeSlice)
	if !ok {
		return func(*engine4scope, *resolutionState) any { return nil }
	}

	childNodes := sliceNode.Nodes()
	children := make([]compiledResolver, len(childNodes))
	for i, childNode := range childNodes {
		children[i] = t.compile(childNode)
	}

	return func(scope *engine4scope, state *resolutionState) any {
		values := make([]any, len(children))
		for i, child := range children {
			values[i] = child(scope, state)
		}
		return buildServiceSlice(sliceNode.ServiceType(), values)
	}
}

func panicCircularResolutionName(serviceName string) {
	panic("circular dependency while resolving service [" + serviceName + "]")
}
