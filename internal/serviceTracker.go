// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/go-netcore/core"
)

// ServiceTracker 保存由当前根容器或作用域创建的 core.IDisposable 资源。
// 外部注入的实例不会进入这里；只有容器实际创建的实例才由容器负责释放。
type ServiceTracker struct {
	mutex   sync.Mutex
	closed  atomic.Bool
	entries []any
	seen    map[any]struct{}
}

func (t *ServiceTracker) Ctor() { t.seen = make(map[any]struct{}) }

func (t *ServiceTracker) Track(value any) {
	if value == nil || !t.isDisposableValue(value) {
		return
	}

	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.closed.Load() {
		return
	}
	if reflect.ValueOf(value).Comparable() {
		if _, exists := t.seen[value]; exists {
			return
		}
		t.seen[value] = struct{}{}
	}
	t.entries = append(t.entries, value)
}

// Dispose 按创建逆序释放全部资源。单个资源 panic 会被恢复，后续资源仍会继续释放。
func (t *ServiceTracker) Dispose() {
	if !t.closed.CompareAndSwap(false, true) {
		return
	}
	t.mutex.Lock()
	entries := t.entries
	t.entries = nil
	t.seen = nil
	t.mutex.Unlock()

	for i := len(entries) - 1; i >= 0; i-- {
		t.disposeServiceValue(entries[i])
	}
}

func (t *ServiceTracker) isClosed() bool {
	return t.closed.Load()
}

func (t *ServiceTracker) count() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return len(t.entries)
}

func (t *ServiceTracker) isDisposableValue(value any) bool {
	_, ok := value.(core.IDisposable)
	return ok
}

func (t *ServiceTracker) disposeServiceValue(value any) {
	if value == nil {
		return
	}
	defer func() {
		_ = recover()
	}()
	if disposer, ok := value.(core.IDisposable); ok {
		disposer.Dispose()
	}
}
