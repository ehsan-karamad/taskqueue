package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// CreateProjectCounter is a counter for the CreateProject API call.
	CreateProjectCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "taskqueue_create_project_total",
		Help: "The total number of CreateProject calls",
	})
	// DeleteProjectCounter is a counter for the DeleteProject API call.
	DeleteProjectCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "taskqueue_delete_project_total",
		Help: "The total number of DeleteProject calls",
	})
	// CreateQueueCounter is a counter for the CreateQueue API call.
	CreateQueueCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "taskqueue_create_queue_total",
		Help: "The total number of CreateQueue calls",
	})
	// CreateTaskCounter is a counter for the CreateTask API call.
	CreateTaskCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "taskqueue_create_task_total",
		Help: "The total number of CreateTask calls",
	})
)
