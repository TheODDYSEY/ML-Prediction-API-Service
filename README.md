# ML Prediction API Service

A high-performance RESTful API service built in Go for machine learning predictions with PostgreSQL persistence and Redis caching. Designed to handle 500+ requests/second with sub-50ms latency for cached responses.

## Features

- **RESTful API** with prediction, history, health check, and metrics endpoints
- **ML Inference** using a simple pre-trained linear regression model
- **High Concurrency** with goroutine-based worker pool (10 workers)
- **PostgreSQL** for persistent storage of prediction logs
- **Redis** for caching predictions (1-hour TTL)
- **Docker** containerization with multi-stage builds
- **Structured Logging** using Uber's Zap logger
- **Comprehensive Testing** with 80%+ code coverage
- **Performance Metrics** tracking request count, latency, and cache hit rates

## Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────┐
│      API Server (Go)            │
│  ┌──────────────────────────┐   │
│  │  Worker Pool (10 workers)│   │
│  └──────────────────────────┘   │
└────┬──────────────────┬─────────┘
     │                  │
     ▼                  ▼
┌──────────┐      ┌──────────┐
│  Redis   │      │PostgreSQL│
│  Cache   │      │    DB    │
└──────────┘      └──────────┘
```

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, for using Makefile commands)

## Quick Start

### Using Docker Compose (Recommended)

1. Clone the repository:
```bash
git clone https://github.com/yourusername/ml-prediction-api.git
cd ml-prediction-api
```

2. Start all services:
```bash
docker-compose up -d
```

3. Check service health:
```bash
curl http://localhost:8080/health
```

### Local Development

1. Install dependencies:
```bash
go mod download
```

2. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your local database and Redis settings
```

3. Start PostgreSQL and Redis (using Docker):
```bash
docker-compose up -d postgres redis
```

4. Run the application:
```bash
go run cmd/main.go
```

## API Endpoints

### POST /predict

Perform a prediction on input features.

**Request:**
```bash
curl -X POST http://localhost:8080/predict \
  -H "Content-Type: application/json" \
  -d '{
    "features": [1.0, 2.0, 3.0, 4.0]
  }'
```

**Response:**
```json
{
  "value": 15.5,
  "confidence": 0.85,
  "input_hash": "a1b2c3d4",
  "cached": false
}
```

### GET /history

Retrieve paginated prediction history.

**Request:**
```bash
curl "http://localhost:8080/history?page=1&limit=10"
```

**Response:**
```json
{
  "predictions": [
    {
      "id": 1,
      "input": [1.0, 2.0, 3.0, 4.0],
      "result": 15.5,
      "input_hash": "a1b2c3d4",
      "created_at": "2025-10-26T12:00:00Z"
    }
  ],
  "page": 1,
  "limit": 10,
  "total": 100
}
```

### GET /health

Check service health status.

**Request:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "OK",
  "database": "healthy",
  "cache": "healthy",
  "timestamp": "2025-10-26T12:00:00Z"
}
```

### GET /metrics

View service metrics.

**Request:**
```bash
curl http://localhost:8080/metrics
```

**Response:**
```json
{
  "request_count": 1000,
  "prediction_count": 800,
  "cache_hits": 600,
  "cache_misses": 200,
  "cache_hit_rate": "75.00%",
  "avg_latency_ms": "25.50"
}
```

## Configuration

Environment variables (see `.env.example`):

| Variable | Description | Default |
|----------|-------------|---------|
| `ENVIRONMENT` | Environment (development/production) | `development` |
| `SERVER_ADDR` | Server address and port | `:8080` |
| `DATABASE_DSN` | PostgreSQL connection string | `postgres://postgres:postgres@localhost:5432/mlpredictions?sslmode=disable` |
| `REDIS_ADDR` | Redis address | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | `` |
| `REDIS_DB` | Redis database number | `0` |

## Development

### Running Tests

```bash
# Run all tests with coverage
make test

# Or using go directly
go test -v -race -coverprofile=coverage.txt ./...
```

### Linting

```bash
# Run linter
make lint

# Format code
make fmt
```

### Building

```bash
# Build binary
make build

# Build Docker image
make docker-build
```

## Performance Benchmarks

The service is designed to handle high-throughput requests:

- **Target:** 500+ requests/second
- **Cached Response Latency:** <50ms
- **Uncached Response Latency:** <200ms
- **Worker Pool:** 10 concurrent workers
- **Cache TTL:** 1 hour

### Running Benchmarks

```bash
# Go benchmarks
make benchmark

# Load testing with Apache Bench
ab -n 1000 -c 100 -p payload.json -T application/json http://localhost:8080/predict
```

Example `payload.json`:
```json
{"features": [1.0, 2.0, 3.0, 4.0]}
```

## Project Structure

```
.
├── cmd/
│   └── main.go              # Application entry point
├── pkg/
│   ├── api/
│   │   ├── handlers.go      # HTTP handlers and routing
│   │   └── handlers_test.go # API tests
│   ├── cache/
│   │   └── redis.go         # Redis cache implementation
│   ├── db/
│   │   └── postgres.go      # PostgreSQL database logic
│   └── model/
│       ├── inference.go     # ML model and prediction logic
│       └── inference_test.go# Model tests
├── test/                    # Integration tests
├── docker-compose.yml       # Docker Compose configuration
├── Dockerfile               # Multi-stage Docker build
├── Makefile                 # Build and development commands
├── .golangci.yml            # Linter configuration
└── README.md                # This file
```

## ML Model

The current implementation uses a simple linear regression model with hardcoded weights:

```go
y = w1*x1 + w2*x2 + w3*x3 + w4*x4 + bias
```

**Weights:** `[0.5, 0.3, 0.2, 0.1]`  
**Bias:** `10.0`

### Extending with ONNX

To use a real ONNX model:

1. Install ONNX Runtime Go bindings:
```bash
go get github.com/yalue/onnxruntime_go
```

2. Update `pkg/model/inference.go` to load and run ONNX models

## Troubleshooting

### Database Connection Issues

```bash
# Check PostgreSQL is running
docker-compose ps postgres

# View PostgreSQL logs
docker-compose logs postgres
```

### Redis Connection Issues

```bash
# Check Redis is running
docker-compose ps redis

# Test Redis connection
docker-compose exec redis redis-cli ping
```

### Application Logs

```bash
# View application logs
docker-compose logs -f api
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.

## Acknowledgments

- Built with [Gorilla Mux](https://github.com/gorilla/mux) for routing
- Uses [Uber Zap](https://github.com/uber-go/zap) for structured logging
- PostgreSQL driver: [lib/pq](https://github.com/lib/pq)
- Redis client: [go-redis](https://github.com/redis/go-redis)

