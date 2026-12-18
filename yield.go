// ©Hayabusa Cloud Co., Ltd. 2025. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package spin

import (
	"runtime"
	"time"
)

var (
	yieldDuration = 250 * time.Microsecond
	yieldMu       Lock // protects yieldDuration
)

// Yield sleeps for at least the given duration if it is positive.
// For a non-positive duration it calls [runtime.Gosched] without sleeping.
//
// With no argument, Yield uses the default set by [SetYieldDuration],
// initially 250 microseconds. An explicit duration applies only to this call.
func Yield(duration ...time.Duration) {
	yieldMu.Lock()
	d := yieldDuration
	yieldMu.Unlock()
	if len(duration) > 0 {
		d = max(0, duration[0])
	}
	if d > 0 {
		time.Sleep(d)
		return
	}
	runtime.Gosched()
}

// SetYieldDuration changes the package-wide default for [Yield].
// A non-positive duration selects [runtime.Gosched]. SetYieldDuration is
// safe for concurrent use.
func SetYieldDuration(d time.Duration) {
	if d < 0 {
		d = 0
	}
	yieldMu.Lock()
	yieldDuration = d
	yieldMu.Unlock()
}
