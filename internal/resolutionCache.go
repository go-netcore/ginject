// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"sync"

	"github.com/go-netcore/core/collection/generic"
)

// resolutionCall tracks one in-progress construction for a service node.
// Waiters block on done and re-check the published value afterwards.
type resolutionCall struct {
	done        chan struct{}
	owner       *resolutionAttempt
	serviceName string
}

// resolutionState is an immutable chain of nodes currently being resolved.
// It lets factory callbacks detect recursive resolution before waiting on an
// in-flight construction.
type resolutionState struct {
	key     *nodeLocation
	parent  *resolutionState
	attempt *resolutionAttempt
}

func (t *resolutionState) Contains(key *nodeLocation) bool {
	for current := t; current != nil; current = current.parent {
		if current.key == key {
			return true
		}
	}
	return false
}

func pushResolutionState(state *resolutionState, key *nodeLocation) *resolutionState {
	var attempt *resolutionAttempt
	if state != nil {
		attempt = state.attempt
	}
	return &resolutionState{key: key, parent: state, attempt: attempt}
}

func newResolutionState(attempt *resolutionAttempt) *resolutionState {
	return &resolutionState{attempt: attempt}
}

// resolutionCache provides exactly-once construction for singleton and
// scoped service nodes within one lifetime owner.
type resolutionCache struct {
	values    *generic.ConcurrentDictionary[*nodeLocation, any]
	mutex     sync.Mutex
	inFlight  map[*nodeLocation]*resolutionCall
	waitGraph *resolutionWaitGraph
	tracker   *ServiceTracker
}

func (t *resolutionCache) Ctor() {
	t.values = &generic.ConcurrentDictionary[*nodeLocation, any]{}
	t.inFlight = make(map[*nodeLocation]*resolutionCall)
}

func (t *resolutionCache) CtorInit(waitGraph *resolutionWaitGraph, disposer *ServiceTracker) {
	t.Ctor()
	t.waitGraph = waitGraph
	t.tracker = disposer
}

func (t *resolutionCache) GetOrCreate(
	key *nodeLocation,
	serviceName string,
	attempt *resolutionAttempt,
	owned bool,
	factory func() any) any {
	for {
		if value, ok := t.values.TryGet(key); ok {
			return value
		}

		t.mutex.Lock()
		if value, ok := t.values.TryGet(key); ok {
			t.mutex.Unlock()
			return value
		}
		if call, ok := t.inFlight[key]; ok {
			t.mutex.Unlock()
			t.wait(call, serviceName, attempt)
			continue
		}
		call := &resolutionCall{
			done:        make(chan struct{}),
			owner:       attempt,
			serviceName: serviceName,
		}
		t.inFlight[key] = call
		t.mutex.Unlock()

		return t.create(key, call, owned, factory)
	}
}

func (t *resolutionCache) create(
	key *nodeLocation,
	call *resolutionCall,
	owned bool,
	factory func() any) (value any) {
	defer func() {
		t.mutex.Lock()
		delete(t.inFlight, key)
		close(call.done)
		t.mutex.Unlock()
	}()

	value = factory()
	if owned && t.tracker != nil {
		t.tracker.Track(value)
	}
	t.values.TryAdd(key, value)
	return value
}

// wait 在阻塞前登记等待边；等待期间若发现跨 goroutine 循环依赖，
// 当前解析立即 fail-fast，而不是永久阻塞。
func (t *resolutionCache) wait(call *resolutionCall, serviceName string, attempt *resolutionAttempt) {
	if !t.waitGraph.add(attempt, call.owner) {
		panic(
			"circular dependency across goroutines while resolving service [" +
				serviceName + "] and [" + call.serviceName + "]")
	}
	defer t.waitGraph.remove(attempt)
	<-call.done
}
