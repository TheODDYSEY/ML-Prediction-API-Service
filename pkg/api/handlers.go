package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/yourusername/ml-prediction-api/pkg/cache"
	"github.com/yourusername/ml-prediction-api/pkg/db"
	"github.com/yourusername/ml-prediction-api/pkg/model"
	"go.uber.org/zap"
)

// Server represents the API server
type Server struct {
	router     *mux.Router
	db         Database
	cache      CacheStore
	model      *model.MLModel
	logger     *zap.Logger
	workerPool *WorkerPool
	metrics    *Metrics
}

// Metrics tracks API metrics
type Metrics struct {
	mu              sync.RWMutex
	requestCount    int64
	cacheHits       int64
	cacheMisses     int64
	totalLatency    time.Duration
	predictionCount int64
}

// WorkerPool manages concurrent prediction processing
type WorkerPool struct {
	workers  int
	jobQueue chan PredictionJob
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

// PredictionJob represents a prediction task
type PredictionJob struct {
	Input    model.PredictionInput
	Response chan PredictionJobResult
}

// PredictionJobResult represents the result of a prediction job
type PredictionJobResult struct {
	Result *model.PredictionResult
	Error  error
}

// NewServer creates a new API server
func NewServer(database *db.DB, redisCache *cache.Cache, mlModel *model.MLModel, logger *zap.Logger) *Server {
	router := mux.NewRouter()

	ctx, cancel := context.WithCancel(context.Background())
	workerPool := &WorkerPool{
		workers:  10, // 10 concurrent workers
		jobQueue: make(chan PredictionJob, 100),
		ctx:      ctx,
		cancel:   cancel,
	}

	server := &Server{
		router:     router,
		db:         database,
		cache:      redisCache,
		model:      mlModel,
		logger:     logger,
		workerPool: workerPool,
		metrics:    &Metrics{},
	}

	server.setupRoutes()
	server.startWorkers()

	return server
}

// setupRoutes configures the API routes
func (s *Server) setupRoutes() {
	s.router.HandleFunc("/predict", s.handlePredict).Methods("POST")
	s.router.HandleFunc("/history", s.handleHistory).Methods("GET")
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")
	s.router.HandleFunc("/metrics", s.handleMetrics).Methods("GET")

	// Add middleware
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.recoveryMiddleware)
}

// startWorkers initializes the worker pool
func (s *Server) startWorkers() {
	for i := 0; i < s.workerPool.workers; i++ {
		s.workerPool.wg.Add(1)
		go s.worker(i)
	}
	s.logger.Info("Worker pool started", zap.Int("workers", s.workerPool.workers))
}

// worker processes prediction jobs
func (s *Server) worker(id int) {
	defer s.workerPool.wg.Done()

	for {
		select {
		case <-s.workerPool.ctx.Done():
			s.logger.Info("Worker shutting down", zap.Int("worker_id", id))
			return
		case job := <-s.workerPool.jobQueue:
			result, err := s.model.Predict(job.Input)
			job.Response <- PredictionJobResult{Result: result, Error: err}
		}
	}
}

// handlePredict handles POST /predict requests
func (s *Server) handlePredict(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var input model.PredictionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON input")
		return
	}

	// Validate input
	if err := model.ValidateInput(input); err != nil {
		s.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Generate hash for caching
	tempResult, _ := s.model.Predict(input)
	inputHash := tempResult.InputHash

	// Check cache first
	cached, hit, err := s.cache.GetCachedPrediction(ctx, inputHash)
	if err != nil {
		s.logger.Error("Cache error", zap.Error(err))
	}

	if hit && cached != nil {
		// Cache hit
		s.updateMetrics(true, time.Since(start))
		s.respondJSON(w, http.StatusOK, map[string]interface{}{
			"value":      cached.Value,
			"confidence": cached.Confidence,
			"input_hash": inputHash,
			"cached":     true,
			"cached_at":  cached.CachedAt,
		})
		return
	}

	// Cache miss - perform prediction
	s.updateMetrics(false, 0)

	// Submit job to worker pool
	job := PredictionJob{
		Input:    input,
		Response: make(chan PredictionJobResult, 1),
	}

	select {
	case s.workerPool.jobQueue <- job:
		// Job submitted successfully
	case <-time.After(5 * time.Second):
		s.respondError(w, http.StatusServiceUnavailable, "Worker pool is busy")
		return
	}

	// Wait for result
	select {
	case result := <-job.Response:
		if result.Error != nil {
			s.respondError(w, http.StatusInternalServerError, result.Error.Error())
			return
		}

		// Store in cache
		if err := s.cache.SetCachedPrediction(ctx, inputHash, result.Result.Value, result.Result.Confidence); err != nil {
			s.logger.Error("Failed to cache prediction", zap.Error(err))
		}

		// Store in database (async)
		go func() {
			if err := s.db.InsertPrediction(input.Features, result.Result.Value, inputHash); err != nil {
				s.logger.Error("Failed to insert prediction", zap.Error(err))
			}
		}()

		s.updateMetrics(false, time.Since(start))
		s.metrics.incrementPredictions()

		s.respondJSON(w, http.StatusOK, map[string]interface{}{
			"value":      result.Result.Value,
			"confidence": result.Result.Confidence,
			"input_hash": inputHash,
			"cached":     false,
		})

	case <-time.After(10 * time.Second):
		s.respondError(w, http.StatusRequestTimeout, "Prediction timeout")
	}
}

// handleHistory handles GET /history requests
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	predictions, err := s.db.GetPredictionHistory(page, limit)
	if err != nil {
		s.logger.Error("Failed to get prediction history", zap.Error(err))
		s.respondError(w, http.StatusInternalServerError, "Failed to retrieve history")
		return
	}

	total, _ := s.db.GetPredictionCount()

	s.respondJSON(w, http.StatusOK, map[string]interface{}{
		"predictions": predictions,
		"page":        page,
		"limit":       limit,
		"total":       total,
	})
}

// handleHealth handles GET /health requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	health := map[string]interface{}{
		"status":    "OK",
		"timestamp": time.Now(),
	}

	// Check database
	if err := s.db.HealthCheck(); err != nil {
		health["database"] = "unhealthy"
		health["status"] = "degraded"
	} else {
		health["database"] = "healthy"
	}

	// Check cache
	if err := s.cache.HealthCheck(ctx); err != nil {
		health["cache"] = "unhealthy"
		health["status"] = "degraded"
	} else {
		health["cache"] = "healthy"
	}

	status := http.StatusOK
	if health["status"] == "degraded" {
		status = http.StatusServiceUnavailable
	}

	s.respondJSON(w, status, health)
}

// handleMetrics handles GET /metrics requests
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	s.metrics.mu.RLock()
	defer s.metrics.mu.RUnlock()

	avgLatency := float64(0)
	if s.metrics.requestCount > 0 {
		avgLatency = float64(s.metrics.totalLatency.Milliseconds()) / float64(s.metrics.requestCount)
	}

	cacheHitRate := float64(0)
	totalCacheRequests := s.metrics.cacheHits + s.metrics.cacheMisses
	if totalCacheRequests > 0 {
		cacheHitRate = float64(s.metrics.cacheHits) / float64(totalCacheRequests) * 100
	}

	metrics := map[string]interface{}{
		"request_count":    s.metrics.requestCount,
		"prediction_count": s.metrics.predictionCount,
		"cache_hits":       s.metrics.cacheHits,
		"cache_misses":     s.metrics.cacheMisses,
		"cache_hit_rate":   fmt.Sprintf("%.2f%%", cacheHitRate),
		"avg_latency_ms":   fmt.Sprintf("%.2f", avgLatency),
	}

	s.respondJSON(w, http.StatusOK, metrics)
}

// respondJSON sends a JSON response
func (s *Server) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		s.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

// respondError sends an error response
func (s *Server) respondError(w http.ResponseWriter, status int, message string) {
	s.respondJSON(w, status, map[string]string{"error": message})
}

// updateMetrics updates the metrics
func (s *Server) updateMetrics(cacheHit bool, latency time.Duration) {
	s.metrics.mu.Lock()
	defer s.metrics.mu.Unlock()

	s.metrics.requestCount++
	if cacheHit {
		s.metrics.cacheHits++
	} else {
		s.metrics.cacheMisses++
	}
	s.metrics.totalLatency += latency
}

// incrementPredictions increments the prediction counter
func (m *Metrics) incrementPredictions() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.predictionCount++
}

// loggingMiddleware logs all incoming requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		s.logger.Info("Incoming request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_addr", r.RemoteAddr))

		next.ServeHTTP(w, r)

		s.logger.Info("Request completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Duration("duration", time.Since(start)))
	})
}

// recoveryMiddleware recovers from panics
func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", r.URL.Path))
				s.respondError(w, http.StatusInternalServerError, "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// GetRouter returns the HTTP router
func (s *Server) GetRouter() *mux.Router {
	return s.router
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	s.logger.Info("Shutting down server...")
	s.workerPool.cancel()
	s.workerPool.wg.Wait()
	s.logger.Info("All workers stopped")
}
