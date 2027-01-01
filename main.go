package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DSAD4332/assignment2/internal/server"
	"github.com/DSAD4332/assignment2/internal/store"
	"github.com/DSAD4332/assignment2/internal/worker"
)

func main() {
	data := store.NewStore[string, string]()

	api := server.New(data)
	handler := api.Handler()

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	workerDone := worker.Start(ctx, api.Stats)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Println("Server starting on http://localhost:8080")

		err := httpServer.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}

		serverErr <- nil
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if err != nil {
			log.Printf("Server error: %v", err)
		}
		cancel()
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := httpServer.Close(); closeErr != nil {
			log.Printf("Server close error: %v", closeErr)
		}
	}

	cancel()
	<-workerDone

	log.Println("Application stopped")
}
