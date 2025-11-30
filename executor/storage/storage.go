package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// Task represents a task.
type Task struct {
	ID           string
	Name         string
	QueueID      int64
	Payload      []byte
	CreatedOn    time.Time
	ScheduleTime time.Time
}

// Storage is the interface for database operations.
type Storage interface {
	CreateTask(queueID int64, name string, payload json.RawMessage, scheduleTime *time.Time) (string, error)
	GetQueueID(projectName, queueName string) (int64, error)
	GetTasks(limit int) ([]*Task, error)
	DeleteTasks(taskIDs []string) error
	LockTask(taskID string, expiration time.Duration) (bool, error)
	UnlockTask(taskID string) error
}

// ExecutorStorage combines PostgreSQL for task persistence and Redis for distributed locking.
type ExecutorStorage struct {
	pg *PostgresStorage
	rc *redis.ClusterClient
}

// PostgresStorage manages PostgreSQL interactions.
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
		log.Printf("Failed to connect to PostgreSQL. Retrying in 5 seconds... (attempt %d/5)", i+1)
		time.Sleep(5 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL after multiple retries: %w", err)
	}

	return &PostgresStorage{db: db}, nil
}

// NewRedisClient creates and pings a new Redis Cluster client.
func NewRedisClient() (*redis.ClusterClient, error) {
	redisAddrsStr := os.Getenv("REDIS_CLUSTER_HOSTS")
	if redisAddrsStr == "" {
		redisAddrsStr = "localhost:6379" // Default for local testing
	}
	redisAddrs := strings.Split(redisAddrsStr, ",")

	rc := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: redisAddrs,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rc.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis Cluster: %w", err)
	}
	log.Println("Connected to Redis Cluster.")
	return rc, nil
}

// NewExecutorStorage creates a new ExecutorStorage instance.
func NewExecutorStorage() (*ExecutorStorage, error) {
	pgStorage, err := NewPostgresStorage()
	if err != nil {
		return nil, err
	}

	rc, err := NewRedisClient()
	if err != nil {
		return nil, err
	}

	return &ExecutorStorage{pg: pgStorage, rc: rc}, nil
}

// GetQueueID gets the ID of a queue from the database.
func (es *ExecutorStorage) GetQueueID(projectName, queueName string) (int64, error) {
	var queueID int64
	err := es.pg.db.QueryRow("SELECT q.id FROM queues q JOIN projects p ON q.project_id = p.id WHERE q.name = $1 AND p.name = $2", queueName, projectName).Scan(&queueID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("queue '%s' not found in project '%s'", queueName, projectName)
		}
		return 0, err
	}
	return queueID, nil
}

// CreateTask creates a new task in a queue.
func (es *ExecutorStorage) CreateTask(queueID int64, name string, payload json.RawMessage, scheduleTime *time.Time) (string, error) {
	if scheduleTime == nil {
		st := time.Now().Add(1 * time.Second)
		scheduleTime = &st
	}

	taskID := uuid.New().String()
	_, err := es.pg.db.Exec("INSERT INTO tasks (id, name, queue_id, payload, schedule_time) VALUES ($1, $2, $3, $4, $5)", taskID, name, queueID, payload, *scheduleTime)
	if err != nil {
		return "", err
	}
	return taskID, nil
}

// GetTasks gets a batch of tasks from the database and attempts to lock them.
func (es *ExecutorStorage) GetTasks(limit int) ([]*Task, error) {
	rows, err := es.pg.db.Query("SELECT id, name, queue_id, payload, created_on, schedule_time FROM tasks WHERE schedule_time <= NOW() ORDER BY schedule_time ASC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		task := &Task{}
		if err := rows.Scan(&task.ID, &task.Name, &task.QueueID, &task.Payload, &task.CreatedOn, &task.ScheduleTime); err != nil {
			return nil, err
		}

		// Attempt to acquire a lock for the task
		locked, err := es.LockTask(task.ID, 5*time.Minute) // Lock for 5 minutes
		if err != nil {
			log.Printf("Error acquiring lock for task %s: %v", task.ID, err)
			continue // Skip this task if lock fails
		}
		if locked {
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

// DeleteTasks deletes a batch of tasks from the database and releases their locks.
func (es *ExecutorStorage) DeleteTasks(taskIDs []string) error {
	if len(taskIDs) == 0 {
		return nil
	}

	// Delete from PostgreSQL
	placeholders := make([]string, len(taskIDs))
	args := make([]interface{}, len(taskIDs))
	for i, id := range taskIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf("DELETE FROM tasks WHERE id IN (%s)", strings.Join(placeholders, ","))
	_, err := es.pg.db.Exec(query, args...)
	if err != nil {
		return err
	}

	// Release locks in Redis
	for _, id := range taskIDs {
		if err := es.UnlockTask(id); err != nil {
			log.Printf("Error unlocking task %s: %v", id, err)
			// Don't return, try to unlock other tasks
		}
	}

	return nil
}

// LockTask attempts to acquire a distributed lock for a task.
func (es *ExecutorStorage) LockTask(taskID string, expiration time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := fmt.Sprintf("task_lock:%s", taskID)
	// SET key value NX EX expiration
	// NX: Only set the key if it does not already exist.
	// EX: Set the specified expire time, in seconds.
	return es.rc.SetNX(ctx, key, "locked", expiration).Result()
}

// UnlockTask releases a distributed lock for a task.
func (es *ExecutorStorage) UnlockTask(taskID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := fmt.Sprintf("task_lock:%s", taskID)
	_, err := es.rc.Del(ctx, key).Result()
	return err
}