# Method Tracker API

A production-quality Golang REST API server with Redis integration and automatic HTTP method tracking.

## Project Overview

This project implements a clean-architecture REST API that:

- Manages user data (CRUD operations) stored in Redis
- Automatically tracks every HTTP request (endpoint, method, status, latency) via Redis Streams
- Provides a health check endpoint with Redis connectivity verification
- Follows SOLID principles, dependency injection, and structured error handling

## Architecture

```
┌──────────────┐
│   HTTP Client│
└──────┬───────┘
       │
┌──────▼───────────────────────────┐
│          Middleware Chain          │
│  Recovery → RequestID → Logging  │
│          → Tracker               │
└──────┬───────────────────────────┘
       │
┌──────▼───────┐
│   Handlers   │  ← HTTP layer (request/response)
└──────┬───────┘
       │
┌──────▼───────┐
│   Services   │  ← Business logic + validation
└──────┬───────┘
       │
┌──────▼───────┐
│  Repository  │  ← Data access (interface-based)
└──────┬───────┘
       │
┌──────▼───────┐
│    Redis     │  ← Datastore (users + tracking)
└──────────────┘
```

## Folder Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Environment configuration
│   ├── models/
│   │   ├── user.go              # User model + DTOs
│   │   └── tracking.go          # Tracking entry model
│   ├── repository/
│   │   ├── user_repository.go   # User CRUD (Redis Hash + Set)
│   │   └── tracking_repository.go # Tracking storage (Redis Stream)
│   ├── services/
│   │   └── user_service.go      # Business logic + validation
│   ├── handlers/
│   │   ├── user_handler.go      # User HTTP endpoints
│   │   ├── health_handler.go    # Health check endpoint
│   │   └── response.go          # JSON response helpers
│   ├── middleware/
│   │   ├── request_id.go        # UUID request ID generation
│   │   ├── logging.go           # Structured request logging
│   │   └── recovery.go          # Panic recovery
│   └── tracker/
│       └── tracker.go           # Method tracking middleware
├── pkg/
│   └── redis/
│       └── redis.go             # Reusable Redis client
├── routes/
│   └── routes.go                # Route registration
├── scripts/
│   └── seed.go                  # Data seeding script
├── tests/
│   ├── user_service_test.go     # Service unit tests
│   └── user_handler_test.go     # Handler HTTP tests
├── .env.example
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Redis Usage

### User Storage

Users are stored as JSON strings in Redis keys with the format `user:<uuid>`. A Redis Set `users` maintains all user IDs for efficient listing.

```
SET  user:abc123  '{"id":"abc123","name":"Alice","email":"alice@example.com","created_at":"..."}'
SADD users abc123
```

### Method Tracking

Every HTTP request is tracked via **Redis Streams** under the key `tracking:requests`:

```
XADD tracking:requests * endpoint /users method GET status_code 200 duration_ms 18 timestamp 2026-01-01T10:00:00Z request_id abc-def-123
```

#### Example Stored Tracking Entry

```json
{
  "endpoint": "/users",
  "method": "GET",
  "status_code": 200,
  "duration_ms": 18,
  "timestamp": "2026-01-01T10:00:00Z",
  "request_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## Setup Instructions

### Prerequisites

- **Go 1.22+** — [Install Go](https://go.dev/doc/install)
- **Redis 7+** — See Redis installation below

### Redis Installation

**Windows:**
```bash
# Using Chocolatey
choco install redis

# Or download from https://github.com/microsoftarchive/redis/releases

# Start Redis
redis-server
```

**Linux (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install redis-server
sudo systemctl start redis-server
```

**macOS:**
```bash
brew install redis
brew services start redis
```

**Docker:**
```bash
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

### Environment Configuration

```bash
# Copy the example environment file
cp .env.example .env

# Edit .env as needed (defaults work for local Redis)
```

**.env.example contents:**

```env
APP_PORT=8080
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Install Dependencies

```bash
go mod tidy
```

## How to Run

### Using Go directly

```bash
go run cmd/server/main.go
```

### Using Makefile

```bash
make run     # Run the server
make build   # Build binary to ./bin/
make test    # Run tests
make lint    # Run go vet
```

### Seed Sample Data

```bash
go run scripts/seed.go
```

## API Documentation

### Health Check

```
GET /health
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "redis": "connected"
  }
}
```

### Create User

```
POST /users
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-03-13T16:20:00Z"
  }
}
```

### Get All Users

```
GET /users
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2026-03-13T16:20:00Z"
    }
  ]
}
```

### Get User by ID

```
GET /users/{id}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2026-03-13T16:20:00Z"
  }
}
```

**Response (404):**
```json
{
  "success": false,
  "error": {
    "message": "user with id '...' not found"
  }
}
```

### Delete User

```
DELETE /users/{id}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "message": "user deleted successfully"
  }
}
```

## Example curl Requests

```bash
# Health check
curl -s http://localhost:8080/health | jq

# Create a user
curl -s -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}' | jq

# Get all users
curl -s http://localhost:8080/users | jq

# Get user by ID (replace <id> with actual UUID)
curl -s http://localhost:8080/users/<id> | jq

# Delete user
curl -s -X DELETE http://localhost:8080/users/<id> | jq
```

## Example Redis Stored Data

**User data:**
```bash
$ redis-cli GET user:550e8400-e29b-41d4-a716-446655440000
"{\"id\":\"550e8400-e29b-41d4-a716-446655440000\",\"name\":\"John Doe\",\"email\":\"john@example.com\",\"created_at\":\"2026-03-13T16:20:00Z\"}"

$ redis-cli SMEMBERS users
1) "550e8400-e29b-41d4-a716-446655440000"
```

**Tracking stream:**
```bash
$ redis-cli XRANGE tracking:requests - + COUNT 3
1) 1) "1710345600000-0"
   2)  1) "endpoint"
       2) "/users"
       3) "method"
       4) "POST"
       5) "status_code"
       6) "201"
       7) "duration_ms"
       8) "12"
       9) "timestamp"
      10) "2026-03-13T16:20:00Z"
      11) "request_id"
      12) "550e8400-e29b-41d4-a716-446655440000"
```

## Troubleshooting

| Problem | Solution |
|---------|----------|
| `redis ping failed: connection refused` | Ensure Redis is running: `redis-cli ping` should return `PONG` |
| `address already in use` | Another process is using port 8080. Change `APP_PORT` in `.env` |
| `go: module not found` | Run `go mod tidy` to download dependencies |
| Tests fail with import errors | Ensure you run tests from the project root: `go test ./tests/...` |
| `REDIS_DB` parse error | Ensure `REDIS_DB` is a valid integer (default: `0`) |
| Tracking entries not appearing | Check Redis connectivity; tracking is asynchronous — allow a brief delay |

---

## AI Generation Prompt

<details>
<summary>Click to expand the full prompt used to generate this project</summary>

```
You are a senior backend engineer and Golang architect.

Your task is to generate a complete production-quality Golang project that integrates Redis and implements method tracking.

The project must follow clean architecture principles, best practices, and safe coding standards.

The output must include full source code, folder structure, documentation, and a README.md.

-------------------------------------

GENERAL REQUIREMENTS

Language:
- Golang (latest stable version)

Main datastore:
- Redis

Use a stable Redis Go client.

The application must be structured as a REST API server.

-------------------------------------

PROJECT ARCHITECTURE

Follow a clean architecture pattern with clear separation of concerns.

Use the following structure:

cmd/
    server/
        main.go

internal/
    config/
    models/
    repository/
    services/
    handlers/
    middleware/
    tracker/

pkg/
    redis/

routes/

scripts/

tests/

Root files:
- go.mod
- go.sum
- Makefile
- .env.example
- README.md

-------------------------------------

CORE FEATURES

1. Redis Integration

- create reusable Redis client
- connection pooling
- configurable timeout
- environment configuration

Redis will be used for:

1) storing user data
2) storing method tracking logs

-------------------------------------

2. REST API

Create these endpoints:

POST /users
GET /users
GET /users/{id}
DELETE /users/{id}

User model:

id
name
email
created_at

-------------------------------------

3. Method Tracking System

Implement a middleware that tracks every HTTP request.

Each request must log:

endpoint
method
status_code
execution_time_ms
timestamp
request_id

Example log:

{
  "endpoint": "/users",
  "method": "GET",
  "status": 200,
  "duration_ms": 18,
  "timestamp": "2026-01-01T10:00:00Z"
}

Tracking data must be stored in Redis using either:

- Redis Stream
or
- Redis List

-------------------------------------

4. Middleware

Include middleware for:

- request tracking
- request ID generation
- logging
- panic recovery

-------------------------------------

5. Configuration

Use environment variables.

Provide .env.example containing:

APP_PORT=8080

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

-------------------------------------

6. Code Quality

The code must follow:

- SOLID principles
- dependency injection
- clean code naming
- proper error handling
- context timeout for Redis operations
- structured logging
- graceful shutdown

-------------------------------------

7. Security Best Practices

Implement:

- input validation
- JSON response standards
- error wrapping
- no hardcoded credentials

-------------------------------------

8. Additional Endpoint

Create health check endpoint:

GET /health

This endpoint must check Redis connectivity.

-------------------------------------

9. Makefile

Create commands:

make run
make build
make test
make lint

-------------------------------------

10. Testing

Include at least:

- unit test for service layer
- basic API handler test

-------------------------------------

OUTPUT FORMAT

Respond in this exact order:

1. Full project folder structure
2. Installation steps
3. Redis installation instructions
4. Environment configuration
5. Complete source code for each file
6. Example API requests (curl)
7. Example Redis stored data
8. How to run the server
9. README.md content

-------------------------------------

README.md REQUIREMENTS

README.md must include:

1. Project overview
2. Architecture explanation
3. Folder structure explanation
4. Redis usage explanation
5. Method tracking explanation
6. Setup instructions
7. How to run the application
8. API documentation
9. Example curl requests
10. Troubleshooting

-------------------------------------

ADDITIONAL REQUIREMENT

At the end of README.md include a section:

"AI Generation Prompt"

This section must contain the full prompt used to generate the project so the repository remains reproducible.

-------------------------------------

Ensure the generated code is clean, readable, modular, and production-ready.
```

</details>
