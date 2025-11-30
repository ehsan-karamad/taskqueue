package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"taskqueue/executor/storage"
	"time"

	"github.com/gorilla/mux"
)

// CreateTaskRequest represents the request body for creating a task.
type CreateTaskRequest struct {
	Name         string          `json:"name,omitempty"`
	Payload      json.RawMessage `json:"payload"`
	ScheduleTime *time.Time      `json:"schedule_time,omitempty"`
}

// CreateTaskResponse represents the response body for creating a task.
type CreateTaskResponse struct {
	ID string `json:"id"`
}

func main() {
	execStorage, err := storage.NewExecutorStorage()
	if err != nil {
		log.Fatal("Failed to create executor storage:", err)
	}

	// Start the task processor in a separate goroutine
	go taskProcessor(execStorage)

	// Set up and start the HTTP server
	r := mux.NewRouter()
	r.HandleFunc("/projects/{projectName}/queues/{queueName}/tasks", addTaskHandler(execStorage)).Methods("POST")

	fmt.Println("Executor server starting on port 8081...")
	log.Fatal(http.ListenAndServe(":8081", r))
}

func taskProcessor(es *storage.ExecutorStorage) {
	log.Println("Task processor started.")
	for {
		tasks, err := es.GetTasks(1000)
		if err != nil {
			log.Printf("Error getting tasks: %v", err)
			time.Sleep(5 * time.Second) // Wait before retrying
			continue
		}

		if len(tasks) == 0 {
			time.Sleep(5 * time.Second) // Wait before polling again
			continue
		}

		log.Printf("Executing %d tasks...", len(tasks))
		var taskIDs []string
		for _, task := range tasks {
			log.Printf("Executing task: %s (ID: %s)", task.Name, task.ID)
			taskIDs = append(taskIDs, task.ID)
		}

		if err := es.DeleteTasks(taskIDs); err != nil {
			log.Printf("Error deleting tasks: %v", err)
		} else {
			log.Printf("%d tasks executed successfully.", len(tasks))
		}
	}
}

func addTaskHandler(es *storage.ExecutorStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		projectName := vars["projectName"]
		queueName := vars["queueName"]

		var req CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		queueID, err := es.GetQueueID(projectName, queueName)
		if err != nil {
			log.Printf("Error getting queue ID: %v", err)
			http.Error(w, "Queue not found", http.StatusNotFound)
			return
		}

		taskID, err := es.CreateTask(queueID, req.Name, req.Payload, req.ScheduleTime)
		if err != nil {
			log.Printf("Error creating task: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(CreateTaskResponse{ID: taskID})
	}
}