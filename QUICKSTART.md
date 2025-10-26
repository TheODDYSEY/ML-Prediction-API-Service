# Quick Start Guide

## Option 1: Using Docker Compose (Recommended)

This is the easiest way to get started. Docker Compose will start PostgreSQL, Redis, and the API service.

### Steps:

1. **Start all services:**
   ```bash
   docker-compose up -d
   ```

2. **Check if services are running:**
   ```bash
   docker-compose ps
   ```

3. **View logs:**
   ```bash
   docker-compose logs -f api
   ```

4. **Test the API:**
   
   **Windows (PowerShell):**
   ```powershell
   .\test_api.ps1
   ```
   
   **Linux/Mac:**
   ```bash
   chmod +x test_api.sh
   ./test_api.sh
   ```

5. **Stop all services:**
   ```bash
   docker-compose down
   ```

## Option 2: Local Development

### Prerequisites:
- Go 1.21+
- PostgreSQL running on localhost:5432
- Redis running on localhost:6379

### Steps:

1. **Install dependencies:**
   ```bash
   go mod download
   ```

2. **Create `.env` file:**
   ```bash
   cp .env.example .env
   ```
   
   Edit `.env` and update the connection strings if needed.

3. **Run the application:**
   ```bash
   go run cmd/main.go
   ```

4. **Or build and run:**
   ```bash
   go build -o ml-prediction-api ./cmd/main.go
   ./ml-prediction-api
   ```

## Testing the API

### Manual Testing with curl:

**Health Check:**
```bash
curl http://localhost:8080/health
```

**Make a Prediction:**
```bash
curl -X POST http://localhost:8080/predict \
  -H "Content-Type: application/json" \
  -d '{"features": [1.0, 2.0, 3.0, 4.0]}'
```

**Get Prediction History:**
```bash
curl http://localhost:8080/history?page=1&limit=10
```

**View Metrics:**
```bash
curl http://localhost:8080/metrics
```

### Running Tests:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -v -coverprofile=coverage.txt ./pkg/...

# Run benchmarks
go test -bench=. ./...
```

## Expected Response Examples

### Health Check Response:
```json
{
  "status": "OK",
  "database": "healthy",
  "cache": "healthy",
  "timestamp": "2025-10-26T12:00:00Z"
}
```

### Prediction Response:
```json
{
  "value": 15.5,
  "confidence": 0.85,
  "input_hash": "a1b2c3d4",
  "cached": false
}
```

### Metrics Response:
```json
{
  "request_count": 100,
  "prediction_count": 80,
  "cache_hits": 60,
  "cache_misses": 20,
  "cache_hit_rate": "75.00%",
  "avg_latency_ms": "25.50"
}
```

## Troubleshooting

### Port Already in Use:
If port 8080 is already in use, change `SERVER_ADDR` in `.env` or `docker-compose.yml`.

### Database Connection Failed:
- Ensure PostgreSQL is running
- Check the `DATABASE_DSN` in your `.env` file
- For Docker: `docker-compose logs postgres`

### Redis Connection Failed:
- Ensure Redis is running
- Check the `REDIS_ADDR` in your `.env` file
- For Docker: `docker-compose logs redis`

### Docker Build Issues:
```bash
# Rebuild without cache
docker-compose build --no-cache

# Remove old containers and volumes
docker-compose down -v
```

## Performance Testing

### Using Apache Bench (ab):

```bash
# Install Apache Bench (if not installed)
# Windows: Download from Apache website
# Linux: sudo apt-get install apache2-utils
# Mac: brew install httpd

# Create payload file
echo '{"features": [1.0, 2.0, 3.0, 4.0]}' > payload.json

# Run load test (1000 requests, 100 concurrent)
ab -n 1000 -c 100 -p payload.json -T application/json http://localhost:8080/predict
```

### Expected Performance:
- **Throughput:** 500+ requests/second
- **Cached Response Latency:** <50ms
- **Uncached Response Latency:** <200ms

## Next Steps

1. **Customize the ML Model:** Edit `pkg/model/inference.go` to use your own model
2. **Add Authentication:** Implement JWT or API key authentication
3. **Add Rate Limiting:** Protect the API from abuse
4. **Deploy to Cloud:** Use Kubernetes, AWS ECS, or similar
5. **Add Monitoring:** Integrate Prometheus and Grafana
6. **Scale Horizontally:** Run multiple instances behind a load balancer

## Useful Commands

```bash
# Format code
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run

# Tidy dependencies
go mod tidy

# View Docker logs
docker-compose logs -f

# Restart a specific service
docker-compose restart api

# Execute commands in running container
docker-compose exec api sh
```

## Support

For issues or questions, please refer to the main [README.md](README.md) or open an issue on GitHub.

