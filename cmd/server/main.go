package main

import (
	"log"
	"net/http"

	"RestAPI/internal/handlers"
	ht "RestAPI/internal/http"
	"RestAPI/internal/storage"
)

func main() {
	// TODO: подключите конкретную реализацию (in‑memory) интерфейса Storage
	//var store storage.Storage // = memory.New() // реализуйте сами
	var store storage.Storage = storage.NewInMemoryStorage()
	h := handlers.New(store)
	health := handlers.HealthHandlers{Store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", ht.MethodHandler(h.GetTasks, "GET"))           // GET, POST
	mux.HandleFunc("/tasks/create", ht.MethodHandler(h.CreateTask, "POST")) // GET, PUT, DELETE

	mux.HandleFunc("/tasks/", ht.TaskIDHandler(h))

	mux.HandleFunc("/health", ht.MethodHandler(health.CheckHealth, "GET"))

	loggedMux := ht.LoggingMiddleware(mux)

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", loggedMux); err != nil {
		log.Fatal(err)
	}

}
