// ©Hayabusa Cloud Co., Ltd. 2025. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Package spin provides synchronization primitives for short local waits.
//
// When another goroutine will publish a result soon, use [Wait] between
// checks of a synchronized condition. Each polling goroutine keeps its own
// Wait. Use [Pause] for a bounded loop or [Yield] for a timed retry.
//
// Use [Lock] to protect a very short update to shared state. Keep blocking
// operations outside the critical section.
package spin
