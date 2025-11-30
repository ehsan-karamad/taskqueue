package api

import (
	"encoding/json"
	"time"
)

// CreateQueueRequest represents the request body for creating a queue.
type CreateQueueRequest struct {
	RateLimit int `json:"rate_limit"`
	MaxDepth  int `json:"max_depth"`
}

// TaskPayload represents the payload of a task.
type TaskPayload struct {
	URL     string            `json:"url"`
	Body    string            `json:"body"`
	Headers map[string]string `json:"headers"`
}

// CreateTaskRequest represents the request body for creating a task.
type CreateTaskRequest struct {
	Name         string          `json:"name,omitempty"`
	Payload      json.RawMessage `json:"payload"`
	ScheduleTime *time.Time      `json:"schedule_time,omitempty"`
}

// Task represents a task.
type Task struct {
	ID           string          `json:"id"`
	Name         string          `json:"name,omitempty"`
	QueueID      int64           `json:"-"`
	Payload      json.RawMessage `json:"payload"`
	CreatedOn    time.Time       `json:"created_on"`
	ScheduleTime time.Time       `json:"schedule_time"`
}

// CreateTaskResponse represents the response body for creating a task.
type CreateTaskResponse struct {
	ID           string    `json:"id"`
	CreatedOn    time.Time `json:"created_on"`
	ScheduleTime time.Time `json:"schedule_time"`
}