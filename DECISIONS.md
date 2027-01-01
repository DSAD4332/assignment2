# DECISIONS.md

## Self-Check Results

### 1. Race experiment

| Experiment | Result |
|---|---|
| Load generator without a reported data race | 1000 of 1000 requests succeeded |
| Load generator with `-race` | No `DATA RACE` warning was reported in the review |
| Server statistics after 1000 POST requests | Expected request count: 1001, including the `/stats` request |

In my load test, I used multiple goroutines to send 1000 POST requests to the server. According to the review, all 1000 requests succeeded and the race detector did not report a data race. A correct final count does not necessarily mean that the code is race-free, because a race depends on how goroutines access shared memory and when their operations happen. The race detector checks for unsafe concurrent memory access, not just whether the final result is correct.

### 2. RLock and Lock

In `internal/store`, I use `RLock` for read operations such as `Get` and `Snapshot`, because multiple goroutines can read the map at the same time. I use `Lock` for write operations such as `Set` and `Delete`, because changing the map must be protected from other reads and writes. `Snapshot` should return a copy of the internal map rather than the original map. If it returned the original map, other code could change the store without its mutex, causing incorrect results or a data race.

### 3. Worker shutdown

In `main.go`, I create a context using `signal.NotifyContext` to detect an interrupt signal such as Ctrl+C or `SIGTERM`. I pass this context to `worker.Start` together with `api.Stats`, and the worker checks `ctx.Done()` in its `select` loop. The worker closes its `done` channel when it finishes, and `main` waits for that channel after shutting down the HTTP server. If `main` does not wait, the application may exit before the worker has finished its cleanup or printed its shutdown message.

### 4. Change request: count 4xx responses

I would add a `ClientErrors` counter to the server statistics so that `/stats` also reports how many requests ended with a 4xx status. I would count these responses in the request-counting middleware in `internal/server/server.go`, where the response status is available before it is written to the client. The response writer wrapper would need to record the status code so the middleware can identify 400–499 responses. I would protect the new counter with `atomic.Uint64`, using its `Add` and `Load` methods to make concurrent updates and reads safe.

### 5. Checkpoint review

The review found that the load generator completed all 1000 requests without a reported data race, but Ctrl+C did not shut down the worker cleanly and the 404 response message was incorrect. `Stats()` and `getStats` copied the entire map just to count its keys, so I planned to add a `Len()` method to the store and use it in both places. The required improvements were graceful shutdown using a context and a `done` channel, correcting the 404 response, and using `Len()` instead of copying the map just to count entries.