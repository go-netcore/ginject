// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

//**************************************************************************
//* nodeRelation
//*
//* Create by 18lii 2021-3-29
//*
//* The relationship between visitor nodes, which caches the serviceType
//* of the visitor node context each time it is retrieved, and checks
//* whether it is cyclically referenced.
//*
//***************************************************************************

type nodeRelation struct {
	_map map[nodeRegistrationKey]struct{} /* 节点关系缓存 */
}

func (t *nodeRelation) Ctor() {
	t._map = map[nodeRegistrationKey]struct{}{}
}

// CheckCircle 检查要获取的服务是否存在循环引用，若检查失败，则抛出异常
func (t *nodeRelation) CheckCircle(key nodeRegistrationKey, name string) {
	if _, o := t._map[key]; o {
		panic("circular dependency:[" + name + "]")
	}
}

//Add 添加一个关系元素
/*
key: 类型唯一标识
*/
func (t *nodeRelation) Add(key nodeRegistrationKey) {
	t._map[key] = struct{}{}
}

//Remove 移除一个关系元素，用于服务提供程序引擎初始化
/*
serviceDescriptors: 服务注册类型信息集合

callback: 服务提供程序引擎回调类实例
*/
func (t *nodeRelation) Remove(key nodeRegistrationKey) {
	delete(t._map, key)
}
