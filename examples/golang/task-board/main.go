package main

import (
	"log"
	"net/http"
	"os"
	"task-board/api"
	"task-board/service"
	"task-board/store"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	repo := store.New()
	svc := service.New(repo)
	log.Printf("task board listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, api.New(svc)))
}
