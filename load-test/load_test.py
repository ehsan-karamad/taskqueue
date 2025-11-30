import requests
import time
import json
import random
import string

# The base URL of the API server
BASE_URL = "http://localhost:8080"

def random_string(length=10):
    """Generate a random string of fixed length."""
    letters = string.ascii_lowercase
    return ''.join(random.choice(letters) for i in range(length))

def create_project(project_name):
    """Creates a project."""
    url = f"{BASE_URL}/projects/{project_name}"
    try:
        response = requests.post(url)
        if response.status_code == 201:
            print(f"Project '{project_name}' created successfully.")
        else:
            print(f"Failed to create project '{project_name}'. Status code: {response.status_code}, Response: {response.text}")
    except requests.exceptions.RequestException as e:
        print(f"An error occurred: {e}")

def create_queue(project_name, queue_name):
    """Creates a queue in a project."""
    url = f"{BASE_URL}/projects/{project_name}/queues/{queue_name}"
    data = {"rate_limit": 100, "max_depth": 1000}
    try:
        response = requests.post(url, json=data)
        if response.status_code == 201:
            print(f"Queue '{queue_name}' created successfully in project '{project_name}'.")
        else:
            print(f"Failed to create queue '{queue_name}'. Status code: {response.status_code}, Response: {response.text}")
    except requests.exceptions.RequestException as e:
        print(f"An error occurred: {e}")

def create_task(project_name, queue_name):
    """Creates a task in a queue."""
    url = f"{BASE_URL}/projects/{project_name}/queues/{queue_name}/tasks"
    task_name = f"task-{random_string()}"
    payload = {
        "url": "http://example.com/callback",
        "body": f"This is the body for {task_name}",
        "headers": {"Content-Type": "text/plain"},
    }
    data = {"name": task_name, "payload": payload}
    try:
        response = requests.post(url, json=data)
        if response.status_code == 201:
            print(f"Task '{task_name}' created successfully.")
        else:
            print(f"Failed to create task '{task_name}'. Status code: {response.status_code}, Response: {response.text}")
    except requests.exceptions.RequestException as e:
        print(f"An error occurred: {e}")

if __name__ == "__main__":
    project_name = "load-test-project"
    queue_name = "load-test-queue"

    create_project(project_name)
    create_queue(project_name, queue_name)

    # Ramp up the load
    sleep_time = 5.0
    while sleep_time >= 0.1:
        print(f"Sending request with sleep time: {sleep_time:.2f}s")
        create_task(project_name, queue_name)
        time.sleep(sleep_time)
        sleep_time *= 0.9  # Decrease sleep time by 10% each iteration
