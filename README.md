# Task Queue Application

This is a simple task queue application with a Go API server, a PostgreSQL database, a task executor, and a Redis cluster for task locking. The application is containerized using Docker and can be deployed to a Kubernetes cluster. It also includes monitoring with Prometheus and Grafana.

## Getting Started

### Prerequisites

*   [Docker](https://docs.docker.com/get-docker/)
*   [Minikube](https://minikube.sigs.k8s.io/docs/start/)
*   [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl/)
*   [Helm](https://helm.sh/docs/intro/install/)

#### Install Helm

If you don't have Helm installed, use the following commands:

```bash
# 1. Download the Helm installation script
curl -fsSL -o get_helm.sh https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3

# 2. Make the script executable
chmod 700 get_helm.sh

# 3. Run the script to install Helm
./get_helm.sh

# 4. Verify Helm installation
helm version
```

### Building the Docker Images

1.  **Build the API Server Image:**
    ```bash
    docker build -t taskqueue-api -f frontend/Dockerfile frontend/
    ```

2.  **Build the Executor Image:**
    ```bash
    docker build -t taskqueue-executor -f executor/Dockerfile executor/
    ```

The database image will be pulled from Docker Hub.

## Deployment to Kubernetes

### 1. Start Minikube

Start your local Kubernetes cluster:
```bash
minikube start
```

### 2. Load Docker Images

Load the Docker images you built into the Minikube cluster:
```bash
minikube image load taskqueue-api
minikube image load taskqueue-executor
```

### 3. Deploy Redis Cluster with Helm

First, add the Bitnami Helm repository:
```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update
```

Then, deploy the Redis cluster using the Helm chart. We'll deploy a small cluster with 3 master and 3 replica nodes. This might take a few minutes.
```bash
helm install redis-cluster bitnami/redis-cluster --version 8.8.1 -f k8s/redis-cluster-values.yaml
```

### 4. Apply Other Kubernetes Manifests

Apply the rest of the Kubernetes manifests to deploy the application and monitoring stack:
```bash
kubectl apply -f k8s/
```

### 5. Accessing the Services

1.  **Get the API Server URL:**
    ```bash
    minikube service api-server-service --url
    ```

2.  **Get the Prometheus URL:**
    ```bash
    minikube service prometheus-service --url
    ```

3.  **Get the Grafana URL:**
    ```bash
    minikube service grafana-service --url
    ```

The default Grafana username and password are `admin` and `admin`.

### 6. Test the API

Replace `SERVICE_URL` with the URL you got for the `api-server-service`.

*   **Create a project:**
    ```bash
    curl -X POST ${SERVICE_URL}/projects/my-new-project
    ```

*   **Create a queue:**
    ```bash
    curl -X POST ${SERVICE_URL}/projects/my-new-project/queues/my-queue -d '{"rate_limit": 100, "max_depth": 1000}'
    ```

*   **Create a task:**
    ```bash
    curl -X POST ${SERVICE_URL}/projects/my-new-project/queues/my-queue/tasks -d '{"name": "my-task", "payload": {"url": "http://example.com", "body": "...", "headers": {"Content-Type": "application/json"}}}'
    ```

You can observe the logs of the executor to see the tasks being processed:
```bash
kubectl logs -f -l app=executor
```

*   **Delete a project:**
    ```bash
    curl -X DELETE ${SERVICE_URL}/projects/my-new-project
    ```

## Cleanup

### 1. Delete Kubernetes Resources
```bash
# Delete the Helm deployment for Redis
helm uninstall redis-cluster

# Delete all other Kubernetes resources
kubectl delete -f k8s/
```

### 2. Stop Minikube
```bash
minikube stop
```

### 3. Remove Docker Images (Optional)
```bash
docker rmi taskqueue-api taskqueue-executor
```