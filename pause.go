// ©Hayabusa Cloud Co., Ltd. 2025. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package spin

import (
	pausepkg "code.hybscloud.com/spin/internal/pause"
)

const defaultPauseCycles = 30

// Pause inserts a short pause between checks in a bounded polling loop.
// On targets with assembly support, Pause repeats a processor hint without
// calling the scheduler. The cycles argument counts repetitions. The elapsed
// time depends on the processor. An omitted or non-positive count selects 30
// repetitions.
//
// On other targets, including arm and wasm, Pause calls [runtime.Gosched]
// once regardless of the count. For adaptive waiting, use [Wait].
func Pause(cycles ...int) {
	n := defaultPauseCycles
	if len(cycles) > 0 && cycles[0] > 0 {
		n = cycles[0]
	}
	pausepkg.Pause(n)
}
