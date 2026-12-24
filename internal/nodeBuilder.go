// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//***************************************************************************
//* nodeBuilder
//*
//* Create by 18lii 2022-3-19
//*
//* Builder of visitor node, visitor node context used to create a service
//* of a specified registration type.
//*
//***************************************************************************

import (
	"sort"
	"strings"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

type nodeBuilder struct {
	_nodeCache *generic.ConcurrentDictionary[nodeRegistrationKey, IVisitNode] /* 只读属性，节点信息缓存 */
	_lookup    map[uint32][]*ServiceDescriptor                                /* 只读属性，服务描述查找表 */
	_runtimes  []*ServiceDescriptor                                           /* 只读属性，运行时构造规则 */
}

// nodeRegistrationKey 唯一标识一个服务注册项，避免直接解析与集合解析创建不同的缓存键。
type nodeRegistrationKey struct {
	serviceType uint32
	index       int
}

func (t *nodeBuilder) Ctor() {}

func (t *nodeBuilder) Ctor_(descriptors collection.IList[*ServiceDescriptor]) {
	t._nodeCache = &generic.ConcurrentDictionary[nodeRegistrationKey, IVisitNode]{}
	lookup := make(map[uint32][]*ServiceDescriptor)
	runtimes := make([]*ServiceDescriptor, 0)
	descriptors.ForEach(func(i int, descriptor *ServiceDescriptor) {
		if descriptor.IsRuntime() {
			t.validRuntimeCheck(descriptor)
			snapshot := *descriptor
			runtimes = append(runtimes, &snapshot)
			return
		}
		t.validCheck(descriptor) /* 合法性检查 */
		snapshot := *descriptor
		lookup[descriptor.ServiceType().Guid()] =
			append(lookup[descriptor.ServiceType().Guid()], &snapshot)
	})
	t._lookup = lookup
	t._runtimes = runtimes
}

func (t *nodeBuilder) nodeCache() *generic.ConcurrentDictionary[nodeRegistrationKey, IVisitNode] {
	return t._nodeCache
}

func (t *nodeBuilder) descriptorsLookup() map[uint32][]*ServiceDescriptor {
	return t._lookup
}

// GetNode get the visitor node context of the specified registration type,
// the parameter serviceType is the registration type information of the
// service, and the parameter relation is the dependency relationship information.
func (t *nodeBuilder) GetNode(serviceType core.Type, relation *nodeRelation, depth int) IVisitNode {
	return t.GetNodeAt(serviceType, 0, relation, depth)
}

// GetNodeAt 获取指定服务类型与注册索引对应的规范节点。
// 直接解析使用索引 0，集合解析按注册顺序使用各自的索引。
func (t *nodeBuilder) GetNodeAt(serviceType core.Type, index int, relation *nodeRelation, depth int) IVisitNode {
	key := nodeRegistrationKey{serviceType: serviceType.Guid(), index: index}
	var context IVisitNode
	if v, ok := t.nodeCache().TryGet(key); ok {
		context = v
	} else {
		relation.CheckCircle(key, serviceType.Name())
		relation.Add(key)
		defer relation.Remove(key)
		if serviceType.IsSlice() {
			context, ok = t.buildSlice(serviceType, relation, depth)
		} else {
			context, ok = t.BuildNormal(serviceType, relation, index, depth)
		}
		if ok {
			context, _ = t.nodeCache().GetOrAdd(key, context)
		}
	}
	return context
}

// Add a visitor node context of specified registration type.
func (t *nodeBuilder) Add(serviceType core.Type, node IVisitNode) {
	t.nodeCache().TryAdd(nodeRegistrationKey{serviceType: serviceType.Guid(), index: 0}, node)
}

// BuildNormal get a visitor node context of a specified registration
// type (non array, non slice).
func (t *nodeBuilder) BuildNormal(serviceType core.Type, relation *nodeRelation, index int, depth int) (IVisitNode, bool) {
	checkConstructionDepth(depth)

	var node IVisitNode
	key := serviceType.Guid()
	if descriptors, ok := t.descriptorsLookup()[key]; ok {
		if index < 0 || index >= len(descriptors) {
			return nil, false
		}
		descriptor := descriptors[index]
		lifetime := &nodeLocation{key, descriptor.Lifetime()}
		switch {
		case descriptor.ImplementationInstance() != nil: /* 判断单例是否存在 */
			n := &nodeInstance{}
			n.Ctor_(descriptor.ServiceType(), descriptor.ImplementationInstance(), lifetime, Instance)
			node = n
		case descriptor.ImplementationFactory() != nil:
			n := &nodeFactory{}
			n.Ctor_(descriptor.ServiceType(), descriptor.ImplementationFactory(), lifetime, Factory)
			node = n
		case descriptor.ImplementationType() != nil: /* 判断实现类型是否存在 */
			node = t.createCtorNodeContext(descriptor.ServiceType(), descriptor.ImplementationType(), lifetime, relation, depth)
		default:
			panic("invalid service descriptor")
		}
		return node, node != nil
	}
	if index == 0 {
		if runtime := t.matchRuntime(serviceType); runtime != nil {
			lifetime := &nodeLocation{key, runtime.Lifetime()}
			n := &nodeFactory{}
			n.Ctor_(serviceType, func(provider core.IServiceProvider) any {
				return provider.CreateInstance(serviceType)
			}, lifetime, Factory)
			return n, true
		}
	}
	return node, node != nil
}

// matchRuntime 按注册顺序查找与请求类型匹配的运行时构造规则。
func (t *nodeBuilder) matchRuntime(serviceType core.Type) *ServiceDescriptor {
	if serviceType == nil || len(t._runtimes) == 0 {
		return nil
	}
	requestKey, requestGeneric := genericDefinitionKey(serviceType)
	for _, descriptor := range t._runtimes {
		registeredType := descriptor.ServiceType()
		if registeredType.Equals(serviceType) {
			return descriptor
		}
		if !requestGeneric {
			continue
		}
		registeredKey, registeredGeneric := genericDefinitionKey(registeredType)
		if registeredGeneric && registeredKey == requestKey {
			return descriptor
		}
	}
	return nil
}

// genericDefinitionKey 生成忽略闭合泛型参数的匹配键，并保留指针维度。
func genericDefinitionKey(serviceType core.Type) (string, bool) {
	if serviceType == nil || !serviceType.IsGeneric() {
		return "", false
	}
	fullName := serviceType.FullName()
	index := strings.IndexByte(fullName, '[')
	if index <= 0 {
		return "", false
	}
	key := fullName[:index]
	if serviceType.IsPointer() {
		key = "*" + key
	}
	return key, true
}

// 私有方法，构造型服务实例节点解析上下文创建方法，获取一个指定注册类型服务的解析上下文；
// 参数serviceType为服务注册类型信息，
// 参数implementationType为服务实现类型信息，
// 参数cache为访问对象信息，
// 参数relation为依赖关系信息。
func (t *nodeBuilder) createCtorNodeContext(
	serviceType core.Type,
	implementationType core.Type,
	cache *nodeLocation,
	relation *nodeRelation,
	depth int) IVisitNode {
	cs := implementationType.GetConstructors()
	var context nodeCtor
	if len(cs) == 0 {
		context.Ctor(serviceType, implementationType, cache) /* 若实现类型不包含构造器，则直接创建节点信息 */
	} else {
		sort.SliceStable(cs, func(i, j int) bool {
			return len(cs[i].GetParameters(true)) > len(cs[j].GetParameters(true)) /* 按构造函数参数数量从多至少排序 */
		})
		var constructor core.CtorInfo
		sites := []IVisitNode{}
		var ok bool
		for _, ctor := range cs { /* 对构造器集合进行迭代 */
			args := ctor.GetParameters(true)                                    /* 获取当前构造器参数列表 */
			if sites, ok = t.createArgsNodeContext(args, relation, depth); ok { /* 创建参数访问节点上下文 */
				constructor = ctor /* 创建成功，对变量赋值 */
				break              /* 创建成功，退出循环 */
			}
		}
		if constructor == nil {
			return nil
		}
		context.Ctor__(serviceType, cache, constructor, sites) /* 使用构造器初始化访问节点上下文实例 */
	}
	return &context
}

// 构造型节点上下文构造参数创建方法，
// 创建构造器访问节点所需的构造参数访问节点上下文；
// 参数args为构造器参数列表的类型集合
// 参数relation为依赖关系信息。
func (t *nodeBuilder) createArgsNodeContext(
	args []core.ParameterInfo,
	relation *nodeRelation,
	depth int) ([]IVisitNode, bool) {
	var sites []IVisitNode
	for _, v := range args { /* 遍历参数类型集合 */
		site := t.GetNode(v.ParameterType(), relation, depth+1) /* 获取参数的访问节点上下文，递归 */
		if site == nil {
			break /* 任何节点上下文获取失败，则退出循环 */
		}
		sites = append(sites, site)
	}
	return sites, len(sites) == len(args) /* 比较获取的节点上下文与请求参数类型结合的元素数是否一致 */
}

// 集合型访问节点上下文创建方法，创建集合型访问节点所需的上下文;
// 参数serviceType为服务注册类型信息，
// 参数relation为依赖关系信息；
// 2022-4-6添加此方法用以支持获取相同注册类型的服务集合。
func (t *nodeBuilder) buildSlice(serviceType core.Type, relation *nodeRelation, depth int) (IVisitNode, bool) {
	id := serviceType.GetElementType().Guid()
	if items, ok := t.descriptorsLookup()[id]; ok {
		var nodes []IVisitNode
		for i, item := range items {
			if node := t.GetNodeAt(item.ServiceType(), i, relation, depth+1); node != nil {
				nodes = append(nodes, node)
			} else {
				goto ERR
			}
		}
		r := &nodeSlice{}
		r.Ctor_(serviceType, nodes)
		return r, true
	}
ERR:
	return nil, false
}

// 服务类型合法性检查方法，
// 检查注册的服务是否合法，方法中的所有异常均为严重异常，检查失败则抛出异常；
// 参数descriptor为服务注册描述信息。
func (t *nodeBuilder) validCheck(descriptor *ServiceDescriptor) {
	stype := descriptor.ServiceType()
	itype := descriptor.ImplementationType()
	iinst := descriptor.ImplementationInstance()
	ifunc := descriptor.ImplementationFactory()
	ltime := descriptor.Lifetime()
	switch {
	case stype == nil: /* 服务注册类型字段为nil或属性值为nil */
		panic("service type cannot be nil")
	case isReservedServiceType(stype):
		panic("service type [" + stype.FullName() + "] is reserved by the container and cannot be registered")
	case iinst != nil && !core.GetType(iinst).AssignableTo(stype):
		panic("the implementation instance type [" + core.GetType(iinst).FullName() + "] is not assignable to service type [" + stype.FullName() + "]")
	case ltime == Singleton && iinst == nil && itype == nil && ifunc == nil: /* 生命周期为单例时，实现实例字段为nil或属性值为nil */
		panic("implementation instance in the singleton sevice [" + descriptor.ServiceType().Name() + "] is nil")
	case (ltime == Scope || ltime == Transient) && itype == nil && ifunc == nil: /* 声明周期为区域、瞬时时，实现类型字段为nil或属性值为nil */
		panic("implementation type in scope or transient service [" + stype.Name() + "] is nil")
	case stype.IsInterface() && itype != nil && /* 注册类型为接口类型时 */
		!itype.ReflectionReference().AssignableTo(stype.DeclaringReference()) && /* 实现类型的引用类型与注册类型的声明类型不匹配 */
		!itype.ReflectionReference().AssignableTo(stype.ReflectionReference()): /* 实现类型的引用类型与注册类型的引用类型不匹配 */
		panic("the implementation type [" + itype.FullName() + "] not implemented service type[" + stype.FullName() + "]")
	}
}

// validRuntimeCheck 校验运行时构造规则，避免接口或无效生命周期进入节点缓存。
func (t *nodeBuilder) validRuntimeCheck(descriptor *ServiceDescriptor) {
	ltime := descriptor.Lifetime()
	ValidateRuntimeServiceType(descriptor.ServiceType())
	switch {
	case ltime < Singleton || ltime > Transient:
		panic("invalid runtime service lifetime")
	case descriptor.ImplementationInstance() != nil ||
		descriptor.ImplementationFactory() != nil ||
		descriptor.ImplementationType() != nil:
		panic("runtime service descriptor must not provide an implementation")
	}
}

func isReservedServiceType(serviceType core.Type) bool {
	return serviceType.Equals(core.TypeOf[core.IServiceProvider]()) ||
		serviceType.Equals(core.TypeOf[core.IServiceScopeFactory]())
}
