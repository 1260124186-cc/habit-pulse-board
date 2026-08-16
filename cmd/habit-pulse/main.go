package main

import (
	"log"
	"net/http"
	"os"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
	"github.com/1260124186-cc/habit-pulse-board/internal/transport"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	server := transport.NewServer(habits, dashboard)

	log.Printf("habit pulse board listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, server.Handler()))
}
