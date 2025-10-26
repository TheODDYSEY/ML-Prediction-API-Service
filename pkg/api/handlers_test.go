package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/yourusername/ml-prediction-api/pkg/cache"
	"github.com/yourusername/ml-prediction-api/pkg/db"
	"github.com/yourusername/ml-prediction-api/pkg/model"
	"go.uber.org/zap"
)

// Mock implementations for testing
type mockDB struct{}

func (m *mockDB) InsertPrediction(input []float64, result float64, inputHash string) error {
	return nil
}

func (m *mockDB) GetPredictionHistory(page, limit int) ([]db.Prediction, error) {
	return []db.Prediction{
		{
			ID:        1,
			Input:     []byte(`[1.0, 2.0, 3.0, 4.0]`),
			Result:    15.5,
			InputHash: "test_hash",
			CreatedAt: time.Now(),
		},
	}, nil
}

func (m *mockDB) GetPredictionCount() (int64, error) {
	return 10, nil
}

func (m *mockDB) HealthCheck() error {
	return nil
}

func (m *mockDB) Close() error {
	return nil
}

type mockCache struct{}

func (m *mockCache) GetCachedPrediction(ctx context.Context, key string) (*cache.CachedPrediction, bool, error) {
	return nil, false, nil
}

func (m *mockCache) SetCachedPrediction(ctx context.Context, key string, value, confidence float64) error {
	return nil
}

func (m *mockCache) HealthCheck(ctx context.Context) error {
	return nil
}

func (m *mockCache) Close() error {
	return nil
}

func setupTestServer(t *testing.T) *Server {
	logger, _ := zap.NewDevelopment()
	mlModel, _ := model.LoadModel()

	// Create a minimal server for testing
	ctx, cancel := context.WithCancel(context.Background())
	workerPool := &WorkerPool{
		workers:  2,
		jobQueue: make(chan PredictionJob, 10),
		ctx:      ctx,
		cancel:   cancel,
	}

	// Create mock DB and cache
	mockDatabase := &mockDB{}
	mockRedisCache := &mockCache{}

	server := &Server{
		router:     mux.NewRouter(),
		db:         mockDatabase,
		cache:      mockRedisCache,
		model:      mlModel,
		logger:     logger,
		workerPool: workerPool,
		metrics:    &Metrics{},
	}

	server.setupRoutes()
	server.startWorkers()

	return server
}

func TestHealthEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Shutdown()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.GetRouter().ServeHTTP(w, req)

	if w.Code != http.StatusOK && w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status 200 or 503, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if _, ok := response["status"]; !ok {
		t.Error("Response missing 'status' field")
	}
}

func TestMetricsEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Shutdown()

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	server.GetRouter().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	expectedFields := []string{"request_count", "prediction_count", "cache_hits", "cache_misses"}
	for _, field := range expectedFields {
		if _, ok := response[field]; !ok {
			t.Errorf("Response missing '%s' field", field)
		}
	}
}

func TestPredictEndpoint(t *testing.T) {
	server := setupTestServer(t)
	defer server.Shutdown()

	tests := []struct {
		name           string
		payload        interface{}
		expectedStatus int
	}{
		{
			name: "Valid prediction request",
			payload: map[string]interface{}{
				"features": []float64{1.0, 2.0, 3.0, 4.0},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid JSON",
			payload:        "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Empty features",
			payload: map[string]interface{}{
				"features": []float64{},
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error

			if str, ok := tt.payload.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.payload)
				if err != nil {
					t.Fatalf("Failed to marshal payload: %v", err)
				}
			}

			req := httptest.NewRequest("POST", "/predict", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.GetRouter().ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestConcurrentPredictions(t *testing.T) {
	server := setupTestServer(t)
	defer server.Shutdown()

	numRequests := 50
	done := make(chan bool, numRequests)

	for i := 0; i < numRequests; i++ {
		go func() {
			payload := map[string]interface{}{
				"features": []float64{1.0, 2.0, 3.0, 4.0},
			}
			body, _ := json.Marshal(payload)

			req := httptest.NewRequest("POST", "/predict", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.GetRouter().ServeHTTP(w, req)

			done <- true
		}()
	}

	// Wait for all requests to complete
	timeout := time.After(10 * time.Second)
	for i := 0; i < numRequests; i++ {
		select {
		case <-done:
			// Request completed
		case <-timeout:
			t.Fatal("Timeout waiting for concurrent requests")
		}
	}
}

func BenchmarkPredictEndpoint(b *testing.B) {
	server := setupTestServer(&testing.T{})
	defer server.Shutdown()

	payload := map[string]interface{}{
		"features": []float64{1.0, 2.0, 3.0, 4.0},
	}
	body, _ := json.Marshal(payload)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/predict", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		server.GetRouter().ServeHTTP(w, req)
	}
}
