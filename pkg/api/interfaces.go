package api

import (
	"context"

	"github.com/yourusername/ml-prediction-api/pkg/cache"
	"github.com/yourusername/ml-prediction-api/pkg/db"
)

// Database interface for database operations
type Database interface {
	InsertPrediction(input []float64, result float64, inputHash string) error
	GetPredictionHistory(page, limit int) ([]db.Prediction, error)
	GetPredictionCount() (int64, error)
	HealthCheck() error
	Close() error
}

// CacheStore interface for cache operations
type CacheStore interface {
	GetCachedPrediction(ctx context.Context, key string) (*cache.CachedPrediction, bool, error)
	SetCachedPrediction(ctx context.Context, key string, value, confidence float64) error
	HealthCheck(ctx context.Context) error
	Close() error
}

