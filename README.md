# GO-NETCORE 依赖注入容器

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/ginject.svg)](https://pkg.go.dev/github.com/go-netcore/ginject)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/ginject/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/ginject.svg?style=flat-square)](https://github.com/go-netcore/ginject/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`ginject` 是 [Go](https://go.dev/) 实现的 GO-NETCORE 依赖注入容器，提供显式服务注册、三种生命周期、作用域隔离、构造器注入和确定性资源释放。它实现 `github.com/go-netcore/core` 定义的 `core.IServiceProvider`、`core.IServiceScope` 和 `core.IServiceScopeFactory` 契约。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/ginject)
- [源码仓库](https://github.com/go-netcore/ginject)

## 使用要求

- Go 1.21 或更高版本。
- 依赖 `github.com/go-netcore/core v1.0.8` 或兼容版本。
- 以 `Ctor` 为前缀的方法会被识别为构造器候选；容器按参数数量从多到少选择第一个可满足的构造器，并只执行该构造器。
- 无参 `Ctor()` 只是无参候选构造器，不会在其他构造器之前被隐式执行。
- 容器不自动扫描程序集，所有服务必须显式注册。

## 安装

```bash
go get github.com/go-netcore/ginject@latest
```

## 快速开始

```go
package main

import (
	"fmt"

	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
)

type Greeter interface {
	Greet() string
}

type EnglishGreeter struct{}

func (*EnglishGreeter) Ctor() {}

func (*EnglishGreeter) Greet() string { return "hello" }

type App struct {
	greeter Greeter
}

func (*App) Ctor() {}

func (t *App) Ctor_(greeter Greeter) {
	t.greeter = greeter
}

func (t *App) Run() {
	fmt.Println(t.greeter.Greet())
}

func main() {
	services := &ginject.ServiceCollection{}
	services.Ctor()

	ginject.AddSingleton[Greeter, *EnglishGreeter](services)
	ginject.AddTransient[*App, *App](services)

	provider := services.BuildServiceProvider()
	defer func() {
		if disposable, ok := provider.(core.IDisposable); ok {
			disposable.Dispose()
		}
	}()

	app := ginject.GetRequiredService[*App](provider)
	app.Run()
}
```

`BuildServiceProvider()` 会基于当前注册信息构建只读解析快照，构建后继续修改 `ServiceCollection` 不会影响已创建的 provider。

## 生命周期

| 生命周期 | 实例范围 | 释放位置 |
| --- | --- | --- |
| `Singleton` | 整个 provider 生命周期内唯一 | provider 的 `Dispose()` |
| `Scope` | 同一作用域内唯一，不同作用域隔离 | scope 的 `Dispose()` |
| `Transient` | 每次解析创建新实例 | 发起解析的根容器或作用域，通过 `Dispose()` 释放 |

```go
type RequestContext struct{}

func (*RequestContext) Ctor() {}

ginject.AddScope[*RequestContext, *RequestContext](services)
provider := services.BuildServiceProvider()

scope := provider.CreateScope()
defer func() {
	if disposable, ok := scope.(core.IDisposable); ok {
		disposable.Dispose()
	}
}()

ctx := ginject.GetRequiredService[*RequestContext](scope.ServiceProvider())
_ = ctx
```

作用域不应跨请求或 goroutine 长期复用。释放后的作用域和 provider 会拒绝新的解析请求。

## 资源释放

容器只跟踪自己创建且实现 `core.IDisposable` 的实例，并按创建逆序同步释放。释放操作是幂等的；`Dispose()` 没有返回值，释放错误由实现自行处理。单个资源的 `Dispose()` panic 会被恢复且不中断后续释放，容器不会记录或上报该 panic。

- 在作用域内解析的作用域服务、瞬态服务及其依赖，由该作用域的 `Dispose()` 释放。
- 单例及其依赖，以及在根 provider 上解析的瞬态服务及其依赖，由根 provider 的 `Dispose()` 释放。
- 通过 `AddsSingletonByInstance` 注入的实例所有权仍属于调用方，容器不会释放它。
- 工厂中自行创建但未返回给容器的资源，需要由工厂或调用方自行管理。

## 注册与解析

泛型 API 适合业务代码；`core.Type` API 适合需要动态类型元数据的场景。

```go
import "github.com/go-netcore/core"

services.AddSingleton(core.TypeOf[Greeter](), core.TypeOf[*EnglishGreeter]())
service := provider.GetRequiredService(core.TypeOf[Greeter]())

greeter := ginject.GetRequiredService[Greeter](provider)
optional, ok := ginject.GetService[Greeter](provider)
all := ginject.GetServices[Greeter](provider)

_, _, _ = service, optional, ok
_, _ = greeter, all
```

| API | 用途 |
| --- | --- |
| `AddSingleton` / `AddScope` / `AddTransient` | 按实现类型注册服务 |
| `AddSingletonByFactory` / `AddScopeByFactory` / `AddTransientByFactory` | 按工厂注册服务，首次解析时执行 |
| `AddsSingletonByInstance` | 注入已经存在的外部实例，容器不接管所有权 |
| `AddRuntime` | 注册运行时构造规则，可用于具体泛型类型的回退构造 |
| `TryAdd` / `TryAddByFactory` / `TryAddByServiceDescriptor` | 类型不存在时才注册 |
| `Replace` / `ReplaceByFactory` / `ReplaceByServiceDescriptor` | 替换已有注册，不存在时新增 |
| `Clone` | 复制当前注册集合 |
| `GetService[T]` | 可选解析，缺失时返回零值和 `false` |
| `GetRequiredService[T]` | 必需解析，缺失时 panic |
| `GetServices[T]` | 获取同一服务类型的全部注册，保持注册顺序 |
| `CreateInstance[T]` | 使用容器补全构造参数后创建目标类型 |
| `provider` / `scope` 的 `Dispose()`（`core.IDisposable`） | 确定性释放容器拥有的资源 |

`GetServices[T]` 要求同一服务类型存在多次注册；未注册时返回空切片。工厂返回值的运行时类型必须可赋值给注册类型，否则解析会 panic。

### 运行时构造注册

`AddRuntime(serviceType, lifetime)` 用于注册一个运行时构造规则，生命周期仍然只有 `Singleton`、`Scope` 和 `Transient` 三种。它与普通注册共享相同的生命周期缓存、作用域约束和释放跟踪，但实例由 `IServiceProvider.CreateInstance` 创建。

当注册的类型是闭合泛型时，容器将它视为泛型定义令牌：解析同一个泛型定义下的其他闭合类型时，`GetService` 会用实际请求的闭合类型调用 `CreateInstance`。例如：

```go
services.AddRuntime(core.TypeOf[*GenericService[any]](), ginject.Singleton)

service := ginject.GetRequiredService[*GenericService[Request]](provider)
```

运行时规则遵循以下优先级和边界：

- 同一类型的显式注册始终优先于运行时规则，即使显式注册在 `AddRuntime` 之后添加。
- 多个运行时规则匹配同一泛型定义时，按注册顺序使用第一个匹配项。
- `AddRuntime` 只影响 `GetService` 的单值解析，不会向 `GetServices` 自动增加条目。
- 泛型匹配只忽略闭合类型参数，仍区分指针、值类型和不同泛型定义；`T` 与 `*T` 不会互相匹配。
- `AddRuntime` 在注册时校验类型必须可由 `IServiceProvider.CreateInstance` 创建且能被运行时规则解析：nil、接口（包括指向接口的指针）、容器保留类型 `core.IServiceProvider`、`core.IServiceScopeFactory`，以及保留给 `GetServices` 的切片类型会立即 panic。无构造器的具体类型、指针、映射、通道、函数、数组、基础类型和结构体可按 `CreateInstance` 规则产生零值，因此不会被提前拒绝。`ILogger[T]` 这类接口不能作为 `AddRuntime` 的类型；Go 反射也不能在运行时把 `*GenericLogger[any]` 合成为 `*GenericLogger[T]`，需要显式注册关闭类型实现。
- 构造参数能否满足取决于最终容器的注册结果，因此在解析实际闭合类型时校验；依赖可以在 `AddRuntime` 之后注册。
- 已注册的构造依赖继续通过当前作用域解析，因此单例依赖作用域服务、根容器解析作用域服务仍会 panic；未注册的具体类型依赖会按 `CreateInstance` 的原有规则直接构造。
- 与 `CreateInstance` 一致，只有最终返回给容器的实例会被释放跟踪；递归构造但未注册的内部 `IDisposable` 依赖不会被单独跟踪。
- `Transient` 运行时服务每次解析都会重新执行反射构造，性能低于已编译的普通构造节点；高频路径应优先使用显式注册或工厂注册。

## 构造器注入

`ginject` 按参数数量从多到少选择第一个所有参数均可解析的构造器。构造参数可以来自容器，也可以由 `CreateInstance` 的调用方按参数顺序提供。

容器只执行最终选中的构造器，不会在调用 `Ctor_(...)` 前隐式执行无参 `Ctor()`。如果多个构造器需要复用初始化逻辑，应由构造器显式调用公共初始化方法，不能依赖无参 `Ctor()` 的前置执行。

```go
type Report struct {
	greeter Greeter
	name    string
}

func (*Report) Ctor() {}

func (t *Report) Ctor_(greeter Greeter, name string) {
	t.greeter = greeter
	t.name = name
}

report := ginject.CreateInstance[*Report](provider, "daily")
_ = report
```

循环依赖不会自动解析，容器会在检测到循环时 panic。单例不能依赖作用域服务，根 provider 也不能直接解析作用域服务；这类依赖必须放入同一作用域内的服务。

## 解析引擎

容器在首次解析服务时，将访问者节点图编译为可复用的解析闭包，并在当前 provider 内缓存；后续解析直接复用已编译路径。

## 并发与边界

- 已构建的 `core.IServiceProvider` 支持并发解析；同一单例或同一作用域服务的首次构造保证只执行一次。
- `core.IServiceProvider` 和 `core.IServiceScopeFactory` 是容器保留类型，由容器自动提供；显式注册会在 `BuildServiceProvider` 阶段 panic。
- 注册阶段的 `ServiceCollection` 不应被多个 goroutine 并发修改。
- provider 是注册信息的只读快照，应在启动阶段完成注册后再对外提供服务。
- 作用域不是并发安全的隔离边界，不应在请求结束后继续使用，也不应在多个请求间共享。
- 容器基于反射实现构造与依赖解析；极高性能敏感的路径应通过基准测试评估，并优先使用工厂注册。
- 传给工厂的 provider 携带当前解析上下文，只应在工厂执行期间使用，不应长期保存。

### 工厂内禁止并发复用传入的 provider

**不要在工厂回调中启动多个 goroutine，并让它们共享传入的 `provider` 并发解析服务。** 该 `provider` 携带当前解析链上下文，只能由当前工厂调用同步使用。这种写法是**精神不正常**的行为，属于错误且不受支持的用法，容器可能把同一解析链上的并发等待误判为跨 goroutine 循环依赖并 panic。

错误示例：

```go
services.AddSingletonByFactory(core.TypeOf[*Service](), func(provider core.IServiceProvider) any {
	go func() {
		provider.GetRequiredService(core.TypeOf[*Dependency]())
	}()
	go func() {
		provider.GetRequiredService(core.TypeOf[*Dependency]())
	}()
	return &Service{}
})
```

容器不保证这种写法的行为。工厂应在当前调用内同步解析所需依赖并返回实例；确实需要并发解析时，应在 provider 构建完成后由普通业务路径发起，而不是在工厂回调内创建 goroutine 共享工厂入参 provider。

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
