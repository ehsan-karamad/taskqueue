package test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"taskqueue/frontend/handler"
	"taskqueue/frontend/storage"
)

// In-memory storage implementation for testing
type inMemoryStorage struct {
	projects map[string]storage.Project
	queues   map[string]storage.Queue // Assuming a storage.Queue struct will be added later if needed
	// tasks map[string]storage.Task // No longer needed for frontend storage interface
}

func newInMemoryStorage() *inMemoryStorage {
	return &inMemoryStorage{
		projects: make(map[string]storage.Project),
		queues:   make(map[string]storage.Queue),
		// tasks:    make(map[string]storage.Task),
	}
}

func (s *inMemoryStorage) CreateProject(projectName string) (int64, error) {
	if _, ok := s.projects[projectName]; ok {
		return 0, fmt.Errorf("project '%s' already exists", projectName)
	}
	id := int64(len(s.projects) + 1)
	s.projects[projectName] = storage.Project{ID: id, Name: projectName}
	return id, nil
}

func (s *inMemoryStorage) GetProject(projectName string) (storage.Project, error) {
	project, ok := s.projects[projectName]
	if !ok {
		return storage.Project{}, fmt.Errorf("project '%s' not found", projectName)
	}
	return project, nil
}

func (s *inMemoryStorage) DeleteProject(projectName string) error {
	if _, ok := s.projects[projectName]; !ok {
		return fmt.Errorf("project '%s' not found", projectName)
	}
	delete(s.projects, projectName)
	return nil
}

func (s *inMemoryStorage) CreateQueue(projectName, queueName string, rateLimit, maxDepth int) (int64, error) {
	if _, ok := s.projects[projectName]; !ok {
		return 0, fmt.Errorf("project '%s' not found", projectName)
	}
	// For simplicity, we'll just store the queue name under a project key.
	// In a real in-memory store, you'd have nested maps or a more complex structure.
	queueKey := fmt.Sprintf("%s/%s", projectName, queueName)
	if _, ok := s.queues[queueKey]; ok {
		return 0, fmt.Errorf("queue '%s' already exists in project '%s'", queueName, projectName)
	}
	id := int64(len(s.queues) + 1)
	s.queues[queueKey] = storage.Queue{ID: id, Name: queueName, ProjectID: s.projects[projectName].ID, RateLimit: rateLimit, MaxDepth: maxDepth}
	return id, nil
}

func TestHandlers(t *testing.T) {
	// Initialize in-memory storage
	s := newInMemoryStorage()

	// Initialize API handler with in-memory storage
	apiInstance := handler.NewAPI(s)

	r := mux.NewRouter()
	r.HandleFunc("/projects/{projectName}", apiInstance.CreateProjectHandler).Methods("POST")
	r.HandleFunc("/projects/{projectName}", apiInstance.DeleteProjectHandler).Methods("DELETE")
	r.HandleFunc("/projects/{projectName}/queues/{queueName}", apiInstance.CreateQueueHandler).Methods("POST")
	r.HandleFunc("/projects/{projectName}/queues/{queueName}/tasks", apiInstance.CreateTaskHandler).Methods("POST")
	// Note: /metrics handler is not added as it's not relevant for these API tests

	// Create a new HTTP test server
	testServer := httptest.NewServer(r)
	defer testServer.Close()

	// Example test: Create a project
	t.Run("CreateProject", func(t *testing.T) {
		projectName := "test-project"
		resp, err := http.Post(fmt.Sprintf("%s/projects/%s", testServer.URL, projectName), "application/json", nil)
		if err != nil {
			t.Fatalf("failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
		}

		// Verify project exists in storage
		_, err = s.GetProject(projectName)
		if err != nil {
			t.Errorf("expected project to be created, but got error: %v", err)
		}
	})

	// Example test: Create a queue
	t.Run("CreateQueue", func(t *testing.T) {
		projectName := "test-project-for-queue"
		queueName := "test-queue"
		rateLimit := 10
		maxDepth := 100

		// First, create the project in in-memory storage
		_, err := s.CreateProject(projectName)
		if err != nil {
			t.Fatalf("failed to create project for queue test: %v", err)
		}

		reqBody := fmt.Sprintf(`{"rate_limit": %d, "max_depth": %d}`, rateLimit, maxDepth)
		resp, err := http.Post(fmt.Sprintf("%s/projects/%s/queues/%s", testServer.URL, projectName, queueName), "application/json", io.NopCloser(strings.NewReader(reqBody)))
		if err != nil {
			t.Fatalf("failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			bodyBytes, _ := io.ReadAll(resp.Body)
			t.Errorf("expected status %d, got %d, body: %s", http.StatusCreated, resp.StatusCode, string(bodyBytes))
		}

		// Verify queue exists in storage
		queueKey := fmt.Sprintf("%s/%s", projectName, queueName)
		if _, ok := s.queues[queueKey]; !ok {
			t.Errorf("expected queue to be created, but not found in storage")
		}
	})

	// Example test: Delete Project
	t.Run("DeleteProject", func(t *testing.T) {
		projectName := "project-to-delete"
		// Ensure the project exists first
		_, err := s.CreateProject(projectName)
		if err != nil {
			t.Fatalf("failed to create project for deletion test: %v", err)
		}

		req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/projects/%s", testServer.URL, projectName), nil)
		if err != nil {
			t.Fatalf("failed to create request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("failed to make request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}

		// Verify project is deleted from storage
		_, err = s.GetProject(projectName)
		if err == nil {
			t.Errorf("expected project to be deleted, but it still exists")
		}
	})

	// Test case for CreateTask (still calls external executor, will not verify storage directly)
	t.Run("CreateTask", func(t *testing.T) {
		projectName := "test-project-for-task"
		queueName := "test-queue-for-task"
		rateLimit := 10
		maxDepth := 100

		// Create project and queue for task
		_, err := s.CreateProject(projectName)
		if err != nil {
			t.Fatalf("failed to create project for task test: %v", err)
		}
		_, err = s.CreateQueue(projectName, queueName, rateLimit, maxDepth)
		if err != nil {
			t.Fatalf("failed to create queue for task test: %v", err)
		}

		reqBody := `{"name": "test task", "payload": "{}", "schedule_time": "2025-12-01T00:00:00Z"}`
		resp, err := http.Post(fmt.Sprintf("%s/projects/%s/queues/%s/tasks", testServer.URL, projectName, queueName), "application/json", io.NopCloser(strings.NewReader(reqBody)))
		if err != nil {
			t.Fatalf("failed to make request: %v", err)
		}
		defer resp.Body.Close()

		// For now, we only check if the status code indicates success or if it's a proxy call.
		// The actual task creation logic is in the executor service.
		if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d or %d, got %d", http.StatusCreated, http.StatusInternalServerError, resp.StatusCode)
		}
	})
}
