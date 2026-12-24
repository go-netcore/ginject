// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

const _max_stack int = 1024

// checkConstructionDepth 只检查本次节点构建链的深度。不同 goroutine
// 的冷启动构建互不累计，避免并发请求共享全局上限而产生误报。
func checkConstructionDepth(depth int) {
	if depth >= _max_stack {
		panic("service construction stack is full")
	}
}
