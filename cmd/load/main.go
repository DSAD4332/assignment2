package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	serverURL         = "http://localhost:8080"
	goroutineCount    = 50
	requestsPerWorker = 20
)

type DataRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type StatsResponse struct {
	Requests      uint64 `json:"requests"`
	Keys          int    `json:"keys"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	var wg sync.WaitGroup
	var successful atomic.Uint64
	var failed atomic.Uint64

	start := time.Now()

	fmt.Println("Starting load test...")
	fmt.Printf("Goroutines: %d\n", goroutineCount)
	fmt.Printf("Requests per goroutine: %d\n", requestsPerWorker)

	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < requestsPerWorker; j++ {
				data := DataRequest{
					Key:   fmt.Sprintf("worker-%02d-key-%02d", workerID, j),
					Value: fmt.Sprintf("value-%02d-%02d", workerID, j),
				}

				body, err := json.Marshal(data)
				if err != nil {
					failed.Add(1)
					continue
				}

				req, err := http.NewRequest(
					http.MethodPost,
					serverURL+"/data",
					bytes.NewReader(body),
				)
				if err != nil {
					failed.Add(1)
					continue
				}

				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					failed.Add(1)
					continue
				}

				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				if resp.StatusCode == http.StatusCreated {
					successful.Add(1)
				} else {
					failed.Add(1)
				}
			}
		}(i)
	}

	wg.Wait()

	elapsed := time.Since(start)

	fmt.Println("\nLoad test completed.")
	fmt.Printf("Successful requests: %d\n", successful.Load())
	fmt.Printf("Failed requests: %d\n", failed.Load())
	fmt.Printf("Time taken: %v\n", elapsed)

	resp, err := client.Get(serverURL + "/stats")
	if err != nil {
		fmt.Println("Could not retrieve server statistics:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Stats endpoint returned status %d\n", resp.StatusCode)
		return
	}

	var stats StatsResponse

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Println("Could not decode statistics:", err)
		return
	}

	fmt.Println("\nServer statistics:")
	fmt.Printf("Requests: %d\n", stats.Requests)
	fmt.Printf("Stored keys: %d\n", stats.Keys)
	fmt.Printf("Uptime: %d seconds\n", stats.UptimeSeconds)
}
