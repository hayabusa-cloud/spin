// ©Hayabusa Cloud Co., Ltd. 2025. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package spin

import (
	"runtime"
	"sync/atomic"
)

// Lock is a non-fair spin lock for very short critical sections.
// The zero value is unlocked. A Lock must not be copied after first use.
// Keep blocking operations outside the critical section. For general-purpose
// locking, use [sync.Mutex].
//
// For low latency, the fast path uses one fetch-and-add (FAA).
// On x86, even a failed compare-and-swap (CAS) requires write access.
//
// The uintptr counter must not wrap between releases, even with repeated
// failed calls to [Lock.Try].
type Lock struct {
	_ noCopy
	n atomic.Uintptr
}

// Lock acquires the lock by incrementing the counter from 0 to 1.
// To limit write traffic, it retries only after reading zero.
func (sl *Lock) Lock() {
	if sl.n.Add(1) == 1 {
		return
	}
	sl.lockSlow()
}

func (sl *Lock) lockSlow() {
	for i := 0; ; i++ {
		if sl.n.Load() == 0 {
			if sl.n.Add(1) == 1 {
				return
			}
		}
		if i >= 4 {
			runtime.Gosched()
		} else {
			Pause(defaultPauseCycles)
		}
	}
}

// Unlock releases the lock.
func (sl *Lock) Unlock() {
	sl.n.Store(0)
}

// Try makes one attempt to acquire the lock and reports whether it succeeded.
// A failed attempt still increments the counter. [Lock.Unlock] resets it.
// Use [Lock.Lock] to wait for the lock.
func (sl *Lock) Try() bool {
	return sl.n.Add(1) == 1
}
