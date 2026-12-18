# spin

[![Go Reference](https://pkg.go.dev/badge/code.hybscloud.com/spin.svg)](https://pkg.go.dev/code.hybscloud.com/spin)
[![Benchmarks](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml/badge.svg)](https://github.com/hayabusa-cloud/spin/actions/workflows/benchmarks.yml)
[![Codecov](https://codecov.io/gh/hayabusa-cloud/spin/graph/badge.svg)](https://codecov.io/gh/hayabusa-cloud/spin)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Go で短時間の競合を扱うためのスピンロックと適応型スピン待機を提供します。

[English](./README.md) | [简体中文](./README.zh-CN.md) | [Español](./README.es.md) | **日本語** | [Français](./README.fr.md)

## 概要

ある goroutine がメッセージを書き終えるまでに、受け手は共有フラグを何度か確認することがあります。`spin.Wait` は、次の確認までの待ち方を調整します。最初は短いポーズを挟み、再試行を重ねるにつれて Go のスケジューラに実行権を譲る頻度を上げます。

確認回数に上限を設ける場合は、確認の合間に `Pause` を呼びます。次の試行を遅らせるには `Yield` を使います。共有状態を更新するときは、短いクリティカルセクションを `Lock` で保護します。

## インストール

Go 1.27 以降が必要です。

```shell
go get code.hybscloud.com/spin
```

## 使い方

この例ではメッセージを一度だけ受け渡します。送り手は `"ping"` を書き込んでから `atomic.Bool` のフラグを `true` にします。受け手は再試行のたびに同じ `Wait` を使い、`ready.Load()` が `true` を返してからメッセージを読みます。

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

2 つの goroutine が同じロックを使い、64 バイトと 128 バイトのパケットをそれぞれ 1 個ずつ集計します。`wg.Wait()` から戻ると、カウンターの値は 2 パケット、合計 192 バイトです。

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

## Lock と Wait

- `Lock` のゼロ値は未ロック状態で、取得順の公平性は保証されません。`Try()` はロックの取得を一度だけ試みます。`true` が返ったら、更新後に `Unlock()` を呼びます。ブロックする処理はクリティカルセクションの外で行います。汎用の排他制御には `sync.Mutex` を使います。
- ポーリングする goroutine ごとに、ゼロ値の `Wait` を用意します。`WillYield()` は、次の `Once()` が `runtime.Gosched()` を直接呼ぶかどうかを返します。`Reset()` で最初の待機パターンに戻ります。

## Pause と Yield

[回数を制限したポーリング](examples_test.go)では、まずフラグを確認し、その後は最大 4 回までポーズを挟んで、その都度確認します。最初の呼び出しは `false` を返します。フラグを立てると、次の呼び出しでは最初の確認で `true` が返ります。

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

次の再試行を遅らせるには、`Yield` に待ち時間を渡します。この例ではフラグが立たないため、2 回目の確認でも `false` が返ります。

```go
var ready atomic.Bool
ok := ready.Load()
if !ok {
	spin.Yield(100 * time.Microsecond)
	ok = ready.Load()
}
fmt.Println("ready", ok)
```

- アセンブリ実装がある環境では、`Pause(n)` はプロセッサのヒント命令を `n` 回繰り返します。引数を省略するか 0 以下の値を指定すると、繰り返し回数は 30 回になります。所要時間はプロセッサによって異なります。
- `d` が正なら `Yield(d)` は少なくとも `d` の間スリープし、それ以外では `runtime.Gosched()` を呼びます。`Yield()` が使うデフォルトの待ち時間は、初期状態で 250 マイクロ秒です。`SetYieldDuration(d)` で変更すると、すべての呼び出し元に反映されます。

## 対応プラットフォーム

`386`、`amd64`、`arm64`、`loong64`、`ppc64le`、`riscv64`、`s390x` では、`Pause` はアセンブリで実装されています。`arm` や `wasm` を含む他のターゲットでは、`Pause` を呼ぶたびに `runtime.Gosched()` で一度だけ実行権を譲ります。

## ライセンス

[MIT ライセンス](./LICENSE)

©2025 [Hayabusa Cloud Co., Ltd.](https://code.hybscloud.com)
