# OpenAI Go-Kit Microservice

A microservice built with [Go-Kit](https://gokit.io/) that provides a REST API for interacting with OpenAI's chat completion API.

## Features

- Clean architecture following Go-Kit patterns (Service → Endpoint → Transport)
- REST API with JSON request/response
- Structured logging middleware
- Health check endpoint
- Environment-based configuration

## Project Structure

```
gokit-microservice/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── endpoint/
│   │   └── endpoint.go          # Go-Kit endpoints
│   ├── service/
│   │   ├── service.go           # Business logic layer
│   │   └── middleware.go        # Logging middleware
│   └── transport/
│       └── http.go              # HTTP transport layer
├── pkg/
│   └── openai/
│       └── client.go            # OpenAI API client wrapper
├── go.mod
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- OpenAI API key

## Installation

```bash
# Clone or navigate to the project
cd gokit-microservice

# Download dependencies
go mod tidy
```

## Configuration

The service is configured via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | Your OpenAI API key | *required* |
| `PORT` | HTTP server port | `8080` |

## Running the Service

```bash
# Set your OpenAI API key
export OPENAI_API_KEY=your-api-key

# Run the service
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`.

## API Endpoints

### Health Check

```
GET /health
```

**Response:**
```json
{
  "status": "ok"
}
```

### Chat Completion

```
POST /chat/completion
```

**Request Body:**
```json
{
  "prompt": "What is the capital of France?",
  "model": "gpt-3.5-turbo"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `prompt` | string | Yes | The message to send to OpenAI |
| `model` | string | No | OpenAI model to use (default: `gpt-3.5-turbo`) |

**Response:**
```json
{
  "response": "The capital of France is Paris."
}
```

**Error Response:**
```json
{
  "error": "error message"
}
```

## Example Usage

```bash
# Health check
curl http://localhost:8080/health

# Chat completion
curl -X POST http://localhost:8080/chat/completion \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Explain what Go-Kit is in one sentence.",
    "model": "gpt-3.5-turbo"
  }'
```

## Architecture

This service follows the standard Go-Kit layered architecture:

1. **Transport Layer** (`internal/transport/`): Handles HTTP encoding/decoding and routing
2. **Endpoint Layer** (`internal/endpoint/`): Defines request/response types and creates Go-Kit endpoints
3. **Service Layer** (`internal/service/`): Contains business logic and middleware
4. **Client Layer** (`pkg/openai/`): Wraps external API calls

## License

MIT
