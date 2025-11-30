# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app

# Copy the rest of the application source code
COPY . .

# Run go mod tidy to generate go.sum and prune unused dependencies
RUN go mod tidy

# Download all dependencies and vendor them
# This ensures all modules are available locally for the build
RUN go mod vendor

# Build the application using vendored modules
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o /executor

# Final stage
FROM alpine:latest
WORKDIR /
COPY --from=builder /executor /executor
EXPOSE 8081
ENTRYPOINT ["/executor"]