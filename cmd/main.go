package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/yourusername/ml-prediction-api/pkg/api"
	"github.com/yourusername/ml-prediction-api/pkg/cache"
	"github.com/yourusername/ml-prediction-api/pkg/db"
	"github.com/yourusername/ml-prediction-api/pkg/model"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables from .env file (if exists)
	_ = godotenv.Load()

	// Initialize logger
	logger, err := initLogger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting ML Prediction API Service")

	// Load configuration from environment
	config := loadConfig()

	// Connect to PostgreSQL
	logger.Info("Connecting to PostgreSQL...")
	database, err := db.ConnectDB(config.DatabaseDSN, logger)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer database.Close()

	// Run database migrations
	logger.Info("Running database migrations...")
	if err := database.RunMigrations(); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Connect to Redis
	logger.Info("Connecting to Redis...")
	redisCache, err := cache.ConnectRedis(config.RedisAddr, config.RedisPassword, config.RedisDB, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisCache.Close()

	// Load ML model
	logger.Info("Loading ML model...")
	mlModel, err := model.LoadModel()
	if err != nil {
		logger.Fatal("Failed to load model", zap.Error(err))
	}

	// Create API server
	server := api.NewServer(database, redisCache, mlModel, logger)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         config.ServerAddr,
		Handler:      server.GetRouter(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting", zap.String("address", config.ServerAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	logger.Info("ML Prediction API Service is running",
		zap.String("address", config.ServerAddr),
		zap.String("environment", config.Environment))

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	// Shutdown API server workers
	server.Shutdown()

	logger.Info("Server exited successfully")
}

// Config holds application configuration
type Config struct {
	Environment   string
	ServerAddr    string
	DatabaseDSN   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	return &Config{
		Environment:   getEnv("ENVIRONMENT", "development"),
		ServerAddr:    getEnv("SERVER_ADDR", ":8080"),
		DatabaseDSN:   getEnv("DATABASE_DSN", "postgres://postgres:postgres@localhost:5432/mlpredictions?sslmode=disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt gets an environment variable as int or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	
	var value int
	_, err := fmt.Sscanf(valueStr, "%d", &value)
	if err != nil {
		return defaultValue
	}
	return value
}

// initLogger initializes the zap logger
func initLogger() (*zap.Logger, error) {
	env := getEnv("ENVIRONMENT", "development")
	
	var logger *zap.Logger
	var err error
	
	if env == "production" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}
	
	if err != nil {
		return nil, err
	}
	
	return logger, nil
}

