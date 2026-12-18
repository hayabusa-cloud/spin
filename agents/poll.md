# Choose how to retry

Who can make progress while you wait? If the producer and consumer run on the same event loop, return to the loop so the producer can run.

| Situation | Next action |
|---|---|
| A claim failed because another goroutine changed the slot. | Call `wait.Once()` and retry with a fresh load. Keep the same `Wait` so it can adapt. |
| You can afford only a few more checks. | Bound the loop, call `Pause` between checks and return if the last check fails. |
| One retry can wait for a timer. | Pass a positive duration to `Yield` for this call. `SetYieldDuration` changes the default for every caller of `Yield()`. |
| A nonblocking queue is empty. | Return the queue’s empty result, such as `iox.ErrWouldBlock`. If the caller needs a wakeup, register for notification and recheck the queue to catch arrivals during registration. |

In the [message handoff](../README.md#usage), the producer writes once and sets an atomic flag. The consumer can read the message as soon as it observes `true`, even if it skipped the loop. If the producer will reuse the storage, arrange for the consumer to signal when it has finished reading.

Check both paths in your caller. An available result should need no wait. With an idle producer, a [bounded poll](../examples_test.go) should return control after its last check.
