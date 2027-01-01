package worker

import (
	"context"
	"log"
	"time"
)

type StatsFunc func() (uint64, int)

func Start(ctx context.Context, getStats StatsFunc) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		log.Println("Worker started")

		for {
			select {
			case <-ctx.Done():
				log.Println("Worker stopped")
				return

			case <-ticker.C:
				requests, keys := getStats()

				log.Printf(
					"Worker stats: requests=%d, keys=%d",
					requests,
					keys,
				)
			}
		}
	}()

	return done
}
