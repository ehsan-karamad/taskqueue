# Frontend Service

This directory contains the Go frontend service for the Task Queue application.

## Modules

*   **`api/`**: Defines the data structures for API requests and responses (e.g., `CreateQueueRequest`, `TaskPayload`).
*   **`apperror/`**: Provides custom error types and a utility for consistent error responses.
*   **`handler/`**: Contains the HTTP handler functions that process incoming requests, interact with the storage layer, and orchestrate calls to the executor service.
*   **`metrics/`**: Implements Prometheus metrics for monitoring the service's performance and activity.
*   **`storage/`**: Defines the `Storage` interface and its PostgreSQL implementation (`PostgresStorage`) for interacting with the database. It also defines the `Project`, `Queue`, and `Task` data structures used by the storage layer.

## Testing

Integration tests for the frontend service are located in the `frontend/test` directory. These tests boot a test HTTP server and use an in-memory storage implementation to isolate the frontend logic from actual database dependencies.

To run the frontend integration tests, navigate to the `frontend/` directory and execute the following command:

```bash
go test -v ./test
```
