package storage

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"taskqueue/frontend/apperror"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

// Storage is the interface for database operations.
type Storage interface {
	CreateProject(projectName string) (int64, error)
	DeleteProject(projectName string) error
	CreateQueue(projectName, queueName string, rateLimit, maxDepth int) (int64, error)
	GetProject(projectName string) (Project, error)
}

// Project represents a project.
type Project struct {
	ID   int64
	Name string
}

// Queue represents a queue.
type Queue struct {
	ID        int64
	Name      string
	ProjectID int64
	RateLimit int
	MaxDepth  int
}

// Task represents a task.
type Task struct {
	ID           string
	Name         string
	QueueID      int64
	Payload      []byte
	CreatedOn    time.Time
	ScheduleTime time.Time
}

// PostgresStorage implements the Storage interface for PostgreSQL.
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage creates a new PostgresStorage instance.
func NewPostgresStorage() (*PostgresStorage, error) {
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	connStr := fmt.Sprintf("host=%s user=user password=password dbname=taskqueuedb sslmode=disable", dbHost)

	var db *sql.DB
	var err error
	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Failed to connect to database. Retrying in 5 seconds... (attempt %d/5)", i+1)
		time.Sleep(5 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to the database after multiple retries: %w", err)
	}

	storage := &PostgresStorage{db: db}
	storage.createTables()

	return storage, nil
}

func (s *PostgresStorage) createTables() {
	// Projects table
	if _, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS projects (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) UNIQUE NOT NULL
		)`); err != nil {
		log.Fatal(err)
	}

	// Queues table
	if _, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS queues (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
			rate_limit INTEGER,
			max_depth INTEGER,
			UNIQUE(name, project_id)
		)`); err != nil {
		log.Fatal(err)
	}
}

// CreateProject creates a new project.
func (s *PostgresStorage) CreateProject(projectName string) (int64, error) {
	var projectID int64
	err := s.db.QueryRow("INSERT INTO projects (name) VALUES ($1) RETURNING id", projectName).Scan(&projectID)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code.Name() == "unique_violation" {
			return 0, apperror.NewAppError(apperror.ErrCodeProjectExists, fmt.Errorf("project '%s' already exists", projectName))
		}
		return 0, apperror.NewAppError(apperror.ErrCodeInternal, err)
	}
	return projectID, nil
}

// DeleteProject deletes a project and all its queues and tasks.
func (s *PostgresStorage) DeleteProject(projectName string) error {
	result, err := s.db.Exec("DELETE FROM projects WHERE name = $1", projectName)
	if err != nil {
		return apperror.NewAppError(apperror.ErrCodeInternal, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return apperror.NewAppError(apperror.ErrCodeInternal, err)
	}

	if rowsAffected == 0 {
		return apperror.NewAppError(apperror.ErrCodeProjectNotFound, fmt.Errorf("project '%s' not found", projectName))
	}

	return nil
}

// CreateQueue creates a new queue in a project.
func (s *PostgresStorage) CreateQueue(projectName, queueName string, rateLimit, maxDepth int) (int64, error) {
	var projectID int64
	err := s.db.QueryRow("SELECT id FROM projects WHERE name = $1", projectName).Scan(&projectID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, apperror.NewAppError(apperror.ErrCodeProjectNotFound, fmt.Errorf("project '%s' not found", projectName))
		}
		return 0, apperror.NewAppError(apperror.ErrCodeInternal, err)
	}

	var queueID int64
	err = s.db.QueryRow("INSERT INTO queues (name, project_id, rate_limit, max_depth) VALUES ($1, $2, $3, $4) RETURNING id", queueName, projectID, rateLimit, maxDepth).Scan(&queueID)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code.Name() == "unique_violation" {
			return 0, apperror.NewAppError(apperror.ErrCodeQueueExists, fmt.Errorf("queue '%s' already exists in project '%s'", queueName, projectName))
		}
		return 0, apperror.NewAppError(apperror.ErrCodeInternal, err)
	}
	return queueID, nil
}