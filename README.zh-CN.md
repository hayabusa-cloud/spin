# spin

[![Go Reference](https://pkg.go.dev/badge/code.hybscloud.com/spin.svg)](https://pkg.go.dev/code.hybscloud.com/spin)
[![Benchmarks](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml/badge.svg)](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml)
[![Codecov](https://codecov.io/gh/hayabusa-cloud/spin/graph/badge.svg)](https://codecov.io/gh/hayabusa-cloud/spin)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

用于在 Go 中处理短暂竞争的自旋锁和自适应等待原语。

[English](./README.md) | **简体中文** | [Español](./README.es.md) | [日本語](./README.ja.md) | [Français](./README.fr.md)

## 概述

一个 goroutine 写入消息时，另一个 goroutine 可能要多次检查共享标志，才能确认消息已就绪。`spin.Wait` 会调整两次检查之间的等待方式。起初它只做短暂停顿，随着重试次数增加，会更频繁地将执行权交还给 Go 调度器。

如果只打算检查有限次，可以在两次检查之间调用 `Pause`。若要推迟下一次尝试，则使用 `Yield`。更新共享状态时，可用 `Lock` 保护很短的临界区。

## 安装

需要 Go 1.27 或更高版本。

```shell
go get code.hybscloud.com/spin
```

## 用法

这里的消息只传递一次。生产者写入 `"ping"` 后，将 `atomic.Bool` 标志设为 `true`。消费者在重试时复用同一个 `Wait`，只在 `ready.Load()` 返回 `true` 后读取消息。

```go
var message string
var ready atomic.Bool
go func() {
	message = "ping"
	ready.Store(true)
}()

var wait spin.Wait
for !ready.Load() {
	wait.Once()
}
fmt.Println(message)
```

两个 goroutine 共用一把锁，分别统计一个 64 字节的数据包和一个 128 字节的数据包。`wg.Wait()` 返回时，计数器显示共 2 个数据包、192 字节。

```go
var mu spin.Lock
var packets, bytes int

var wg sync.WaitGroup
for _, size := range []int{64, 128} {
	wg.Go(func() {
		mu.Lock()
		packets++
		bytes += size
		mu.Unlock()
	})
}
wg.Wait()
fmt.Println(packets, bytes)
```

## Lock 与 Wait

- `Lock` 的零值表示未加锁。`Lock` 不保证公平性。`Try()` 尝试获取锁一次。如果返回 `true`，更新后应调用 `Unlock()`。将阻塞操作放在临界区之外。通用互斥场景请使用 `sync.Mutex`。
- 每个轮询的 goroutine 都使用自己的 `Wait`，从零值开始。`WillYield()` 表示下一次 `Once()` 是否会直接调用 `runtime.Gosched()`。`Reset()` 恢复初始的等待策略。

## Pause 与 Yield

[限定次数的轮询](examples_test.go)先立即检查一次，随后最多暂停四次，每次暂停后都重新检查。第一次调用返回 `false`。设置标志后，下一次调用在首次检查时就返回 `true`。

```go
var ready atomic.Bool
poll := func() bool {
	for range 4 {
		if ready.Load() {
			return true
		}
		spin.Pause()
	}
	return ready.Load()
}

fmt.Println(poll())
ready.Store(true)
fmt.Println(poll())
```

要推迟一次重试，可以向 `Yield` 传入等待时长。此例中标志始终未设置，因此第二次检查仍返回 `false`。

```go
var ready atomic.Bool
ok := ready.Load()
if !ok {
	spin.Yield(100 * time.Microsecond)
	ok = ready.Load()
}
fmt.Println("ready", ok)
```

- 在采用汇编实现的平台上，`Pause(n)` 将处理器提示指令重复执行 `n` 次。省略参数或传入非正数时，默认重复 30 次。实际耗时取决于处理器。
- `d` 为正时，`Yield(d)` 至少休眠 `d` 指定的时长，否则调用 `runtime.Gosched()`。`Yield()` 使用默认时长，初始值为 250 微秒。`SetYieldDuration(d)` 会为所有调用方更改默认时长。

## 平台支持

`Pause` 在 `386`、`amd64`、`arm64`、`loong64`、`ppc64le`、`riscv64` 和 `s390x` 上采用汇编实现。在 `arm`、`wasm` 等其他目标平台上，每次调用 `Pause` 都会通过 `runtime.Gosched()` 让出一次执行权。

## 许可证

[MIT 许可证](./LICENSE)

©2025 [Hayabusa Cloud Co., Ltd.](https://code.hybscloud.com)
