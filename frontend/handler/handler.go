package handler

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"taskqueue/frontend/api"
	"taskqueue/frontend/apperror"
	"taskqueue/frontend/metrics"
	"taskqueue/frontend/storage"

	"github.com/gorilla/mux"
)

// API holds the dependencies for the API handlers.
type API struct {
	Storage storage.Storage
}

// NewAPI creates a new API instance.
func NewAPI(storage storage.Storage) *API {
	return &API{Storage: storage}
}

// CreateProjectHandler handles the creation of a new project.
func (a *API) CreateProjectHandler(w http.ResponseWriter, r *http.Request) {
	metrics.CreateProjectCounter.Inc()
	vars := mux.Vars(r)
	projectName := vars["projectName"]

	projectID, err := a.Storage.CreateProject(projectName)
	if err != nil {
		log.Printf("Error creating project: %v", err)
		apperror.RespondWithError(w, err)
		return
	}

	log.Printf("Project '%s' created with ID %d", projectName, projectID)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Project '%s' created successfully", projectName)
}

// DeleteProjectHandler handles the deletion of a project.
func (a *API) DeleteProjectHandler(w http.ResponseWriter, r *http.Request) {
	metrics.DeleteProjectCounter.Inc()
	vars := mux.Vars(r)
	projectName := vars["projectName"]

	err := a.Storage.DeleteProject(projectName)
	if err != nil {
		log.Printf("Error deleting project: %v", err)
		apperror.RespondWithError(w, err)
		return
	}

	log.Printf("Project '%s' deleted", projectName)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Project '%s' deleted successfully", projectName)
}

// CreateQueueHandler handles the creation of a new queue.
func (a *API) CreateQueueHandler(w http.ResponseWriter, r *http.Request) {
	metrics.CreateQueueCounter.Inc()
	vars := mux.Vars(r)
	projectName := vars["projectName"]
	queueName := vars["queueName"]

	var req api.CreateQueueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(apperror.ErrCodeBadRequest, err))
		return
	}

	queueID, err := a.Storage.CreateQueue(projectName, queueName, req.RateLimit, req.MaxDepth)
	if err != nil {
		log.Printf("Error creating queue: %v", err)
		apperror.RespondWithError(w, err)
		return
	}

	log.Printf("Queue '%s' created with ID %d in project '%s'", queueName, queueID, projectName)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Queue '%s' created successfully in project '%s'", queueName, projectName)
}

// CreateTaskHandler handles the creation of a new task.
func (a *API) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	metrics.CreateTaskCounter.Inc()
	vars := mux.Vars(r)
	projectName := vars["projectName"]
	queueName := vars["queueName"]

	executorURL := os.Getenv("EXECUTOR_URL")
	if executorURL == "" {
		executorURL = "http://executor-service"
	}

	url := fmt.Sprintf("%s/projects/%s/queues/%s/tasks", executorURL, projectName, queueName)

	resp, err := http.Post(url, "application/json", r.Body)
	if err != nil {
		log.Printf("Error forwarding request to executor: %v", err)
		apperror.RespondWithError(w, apperror.NewAppError(apperror.ErrCodeInternal, err))
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response from executor: %v", err)
		apperror.RespondWithError(w, apperror.NewAppError(apperror.ErrCodeInternal, err))
		return
	}

	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}
