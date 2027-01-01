# Assignment 2 – Concurrent HTTP Data Store

A small HTTP API that stores string key/value pairs in memory. The store is protected by a read/write mutex, the request counter uses an atomic integer, and a background worker periodically logs server statistics.

## Requirements

- Go 1.27 or later (as specified in `go.mod`).
- `curl` for the example requests.
- For the race detector, a working C compiler/toolchain supported by Go on your operating system (`-race` uses cgo).

## Run the server

From the project root (the directory containing `go.mod`):

```sh
go run .
```

The server listens on `http://localhost:8080`. It prints a worker-start message and periodically logs the request count and number of stored keys.

To run with the Go race detector:

```sh
go run -race .
```

Stop the server with **Ctrl+C**. The application handles the interrupt, shuts down the HTTP server with a five-second timeout, cancels the worker, waits for the worker's `done` channel, and then exits.

## API endpoints

All successful responses and API error responses use JSON.

| Method | Endpoint | Description | Success status |
|---|---|---|---|
| `POST` | `/data` | Create or replace a key/value entry | `201 Created` |
| `GET` | `/data` | Return all stored entries | `200 OK` |
| `GET` | `/data/{key}` | Return one entry | `200 OK` |
| `DELETE` | `/data/{key}` | Delete one entry | `200 OK` |
| `GET` | `/stats` | Return request count, key count, and uptime | `200 OK` |

### Sample curl session

Run these commands while the server is running. The examples use `curl`; on Windows, use `curl.exe` in PowerShell if `curl` resolves to the PowerShell web-request alias.

**1. Create an entry — `POST /data`**

```sh
curl.exe -i -X POST http://localhost:8080/data -H "Content-Type: application/json" -d '{\"key\":\"k1\",\"value\":\"hello\"}'
```

Expected status: `201 Created`. Example JSON body:

```json
{"key":"k1","value":"hello"}
```

**2. List entries — `GET /data`**

```sh
curl.exe -i http://localhost:8080/data
```

Example body:

```json
{"k1":"hello","name":"Alice"}
```

**3. Get one entry — `GET /data/{key}`**

```sh
curl.exe -i http://localhost:8080/data/k1
```

Expected status: `200 OK`. Example body:

```json
{"key":"k1","value":"hello"}
```

**4. Delete an entry — `DELETE /data/{key}`**

```sh
curl.exe -i -X DELETE http://localhost:8080/data/k1
```

Expected status: `200 OK`. Example body:

```json
{"key":"k1","value":""}
```

**5. Read statistics — `GET /stats`**

```sh
curl.exe -i http://localhost:8080/stats
```

Example body (the values depend on the requests made and server uptime):

```json
{"requests":5,"keys":0,"uptime_seconds":12}
```

The request counter includes the `/stats` request itself because the middleware increments the counter before passing the request to its handler. For a fresh server, after exactly 1,000 successful POST requests, the first subsequent `/stats` response should therefore report `1001` requests. Other requests made during the session also increase the count.

### Example error responses

Invalid JSON or missing fields produce `400 Bad Request`:

```sh
curl.exe -i -X POST http://localhost:8080/data -H "Content-Type: application/json" -d '{\"key\":\"k2\"}'
```

Getting a key that does not exist produces `404 Not Found` and preserves the key-specific message:

```sh
curl.exe -i http://localhost:8080/data/missing
```

Calling a known endpoint with an unsupported method produces `405 Method Not Allowed`, for example:

```sh
curl.exe -i -X PUT http://localhost:8080/data
```

An unknown path produces `404 Not Found`:

```sh
curl.exe -i http://localhost:8080/unknown
```

## Load generator

Start the server in one terminal, then run this from the project root in another terminal:

```sh
go run ./cmd/load
```

The load generator starts 50 goroutines, each sending 20 POST requests (1,000 requests total) with unique keys. It reports successful and failed requests, elapsed time, and the server's `/stats` response. On a fresh server with no other requests, the final request count is expected to be 1,001: 1,000 POST requests plus the `/stats` request made by the load generator.

## Race-detector test

The race-detector check should be performed with the server itself running under `-race`, not just with the load generator:

```sh
go run -race .
```

While that server is running, send several requests concurrently from another terminal. For example, in a POSIX shell, this sends five POST requests in parallel:

```sh
for n in 1 2 3 4 5; do
  (curl -sS -X POST http://localhost:8080/data \
    -H "Content-Type: application/json" \
    -d "{\"key\":\"parallel-$n\",\"value\":\"value-$n\"}" >/dev/null) &
done
wait
```

Then exercise reads, deletion, and statistics as well:

```sh
curl.exe -sS http://localhost:8080/data
curl.exe -sS http://localhost:8080/data/parallel-1
curl.exe -sS http://localhost:8080/stats
curl.exe -sS -X DELETE http://localhost:8080/data/parallel-1
```

The test is considered clean when the server continues responding and its terminal shows no `WARNING: DATA RACE` / `DATA RACE` report. Stop it with Ctrl+C and check that the worker logs `Worker stopped` and the application exits. The race detector only reports races exercised by the run, so repeat the test or run the load generator against the race-enabled server for broader concurrent coverage.

You can also run the package tests and static checks:

```sh
go test ./...
go test -race ./...
go vet ./...
```

**Testing note:** These are the commands and observations to use when testing this project. Run them on your own Go 1.27 setup before submission and record the results you actually observe; a clean run on one machine does not guarantee that every possible concurrent execution is race-free.
