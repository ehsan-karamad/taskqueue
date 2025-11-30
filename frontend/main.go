package main

import (
	"fmt"
	"log"
	"net/http"
	"taskqueue/frontend/handler"
	"taskqueue/frontend/storage"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	storage, err := storage.NewPostgresStorage()
	if err != nil {
		log.Fatal("Failed to create storage:", err)
	}

	api := handler.NewAPI(storage)

	r := mux.NewRouter()
	r.HandleFunc("/projects/{projectName}", api.CreateProjectHandler).Methods("POST")
	r.HandleFunc("/projects/{projectName}", api.DeleteProjectHandler).Methods("DELETE")
	r.HandleFunc("/projects/{projectName}/queues/{queueName}", api.CreateQueueHandler).Methods("POST")
	r.HandleFunc("/projects/{projectName}/queues/{queueName}/tasks", api.CreateTaskHandler).Methods("POST")
	r.Handle("/metrics", promhttp.Handler())

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
