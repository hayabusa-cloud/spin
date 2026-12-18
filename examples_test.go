// ©Hayabusa Cloud Co., Ltd. 2025. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package spin_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"code.hybscloud.com/spin"
)

func ExampleLock() {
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
	// Output: 2 192
}

func ExampleWait() {
	var message string
	var ready atomic.Bool
	go func() {
		message = "ping"
		ready.Store(true)
	}()

	// The load that observes true makes the message safe to read.
	var wait spin.Wait
	for !ready.Load() {
		wait.Once()
	}
	fmt.Println(message)
	// Output: ping
}

func ExamplePause() {
	var ready atomic.Bool
	poll := func() bool {
		// Check immediately and after at most four pauses.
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
	// Output:
	// false
	// true
}

func ExampleYield() {
	// Allow one delayed retry. The producer stays idle in this example.
	var ready atomic.Bool
	ok := ready.Load()
	if !ok {
		spin.Yield(100 * time.Microsecond)
		ok = ready.Load()
	}
	fmt.Println("ready", ok)
	// Output: ready false
}
