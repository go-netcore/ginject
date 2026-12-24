// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import "sync"

// resolutionAttempt 表示一次逻辑解析链。同一个 goroutine 在工厂内部继续
// 解析依赖时沿用同一个 attempt，从而可以跨 resolutionCache 检测等待环。
type resolutionAttempt struct {
	id uint64
}

// resolutionWaitGraph 记录“当前解析正在等待哪个解析”的有向边。
// 各根容器和子作用域共享同一个等待图，避免跨缓存等待形成检测盲区。
type resolutionWaitGraph struct {
	mutex  sync.Mutex
	nextID uint64
	waits  map[*resolutionAttempt]*resolutionAttempt
}

func (t *resolutionWaitGraph) Ctor() {
	t.waits = make(map[*resolutionAttempt]*resolutionAttempt)
}

func (t *resolutionWaitGraph) newAttempt() *resolutionAttempt {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.nextID++
	return &resolutionAttempt{id: t.nextID}
}

// add 登记 waiter 正在等待 owner。若沿 owner 的等待边能够回到 waiter，
// 说明形成了跨 goroutine 的循环依赖；此时不保留该边并返回 false。
func (t *resolutionWaitGraph) add(waiter *resolutionAttempt, owner *resolutionAttempt) bool {
	if waiter == nil || owner == nil {
		return true
	}
	if waiter == owner {
		return false
	}

	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.waits[waiter] = owner
	for current := owner; current != nil; current = t.waits[current] {
		if current == waiter {
			delete(t.waits, waiter)
			return false
		}
	}
	return true
}

func (t *resolutionWaitGraph) remove(waiter *resolutionAttempt) {
	if waiter == nil {
		return
	}
	t.mutex.Lock()
	delete(t.waits, waiter)
	t.mutex.Unlock()
}

func (t *resolutionWaitGraph) len() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return len(t.waits)
}
