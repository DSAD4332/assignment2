package main

import (
	"log"
	"net/http"

	"github.com/DSAD4332/assignment2/internal/server"
	"github.com/DSAD4332/assignment2/internal/store"
)

func main() {
	data := store.NewStore[string, string]()

	api := server.New(data)

	handler := api.Handler()

	log.Println("Server starting on http://localhost:8080")

	err := http.ListenAndServe(":8080", handler)

	if err != nil {
		log.Fatal("Server error:", err)
	}
}
