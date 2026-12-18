# spin

Use `spin` with Go 1.27 or later for short waits between goroutines. [Choose how to retry](agents/poll.md) based on who can make progress.

- Check a synchronized condition first. If it is false, call `wait.Once()` and check again. Each polling goroutine keeps its own `Wait` across retries. Call `Reset` when reusing it for a new operation.
- Use `Pause` between checks in a bounded loop. For a timed retry, pass a positive duration to `Yield`. `Yield(0)` yields to the scheduler.
- Share one `Lock` for a short update. Never copy a lock after first use. Pair each `Lock` or successful `Try` with one `Unlock`. Keep blocking calls outside the critical section.

From the module root, run `go test -timeout=120s -run '^Example' -v .` to check the [examples](examples_test.go). Run the race detector on the code that shares the data.
