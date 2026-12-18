# spin

[![Go Reference](https://pkg.go.dev/badge/code.hybscloud.com/spin.svg)](https://pkg.go.dev/code.hybscloud.com/spin)
[![Benchmarks](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml/badge.svg)](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml)
[![Codecov](https://codecov.io/gh/hayabusa-cloud/spin/graph/badge.svg)](https://codecov.io/gh/hayabusa-cloud/spin)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Spin locks and adaptive waits for short-lived contention in Go.

**English** | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | [日本語](./README.ja.md) | [Français](./README.fr.md)

## Overview

A consumer may check a shared flag several times before another goroutine finishes writing a message. `spin.Wait` controls how the consumer waits between checks. It starts with brief pauses and yields to the Go scheduler more often as retries accumulate.

For a fixed retry budget, limit the number of checks and call `Pause` between them. Use `Yield` for a timed retry and `Lock` for a short update to shared state.

## Installation

Requires Go 1.27 or later.

```shell
go get code.hybscloud.com/spin
```

## Usage

In this one-time handoff, the producer sets an `atomic.Bool` after writing `"ping"`. The consumer keeps one `Wait` across retries and reads the message only when `ready.Load()` returns `true`.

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

Two goroutines share a lock to count a 64-byte packet and a 128-byte packet. After `wg.Wait()` returns, the counters show 2 packets and 192 bytes.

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

## Lock and Wait

- The zero value of `Lock` is unlocked. The lock makes no fairness guarantee. `Try()` attempts to acquire it once. If it returns `true`, call `Unlock()` after the update. Keep blocking calls outside the critical section. For general-purpose locking, use `sync.Mutex`.
- Give each polling goroutine its own zero-value `Wait`. `WillYield()` reports whether the next `Once()` will call `runtime.Gosched()` directly. `Reset()` restores the initial schedule.

## Pause and Yield

The [polling loop](examples_test.go) checks the flag immediately, then after each of up to four pauses. The first call returns `false`. Once the flag is set, the next call returns `true` on the first check.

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

To delay one retry, pass a duration to `Yield`. The flag stays clear in this example, so the second check still returns `false`.

```go
var ready atomic.Bool
ok := ready.Load()
if !ok {
	spin.Yield(100 * time.Microsecond)
	ok = ready.Load()
}
fmt.Println("ready", ok)
```

- On targets with assembly support, `Pause(n)` repeats a processor hint `n` times. An omitted or non-positive count selects 30 repetitions. The elapsed time depends on the processor.
- `Yield(d)` sleeps for at least `d` when `d` is positive and calls `runtime.Gosched()` otherwise. `Yield()` uses the default duration, initially 250 µs. `SetYieldDuration(d)` changes the default for all callers.

## Platform support

`Pause` uses assembly on `386`, `amd64`, `arm64`, `loong64`, `ppc64le`, `riscv64`, and `s390x`. On other targets, including `arm` and `wasm`, each call to `Pause` yields once through `runtime.Gosched()`.

## License

[MIT License](./LICENSE)

©2025 [Hayabusa Cloud Co., Ltd.](https://code.hybscloud.com)
