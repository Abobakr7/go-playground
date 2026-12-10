package main

import (
	"log"
	"net/http"
	"tasks-api/internal/httpapi"
	"tasks-api/internal/task"
	"time"
)

func main() {
	repo := task.NewMemoryRepository()
	svc := task.New(repo)
	api := httpapi.New(svc)
	handler := httpapi.Chain(api.Routes(),
		httpapi.RequestID,
		httpapi.Logging,
		httpapi.Recover,
		httpapi.CORS([]string{"http://localhost:30000"}),
		httpapi.Timeout(5*time.Second))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
