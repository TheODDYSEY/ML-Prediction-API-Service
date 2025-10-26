package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// Prediction represents a prediction record in the database
type Prediction struct {
	ID        int64           `json:"id"`
	Input     json.RawMessage `json:"input"`
	Result    float64         `json:"result"`
	InputHash string          `json:"input_hash"`
	CreatedAt time.Time       `json:"created_at"`
}

// DB wraps the database connection
type DB struct {
	conn   *sql.DB
	logger *zap.Logger
}

// ConnectDB establishes a connection to PostgreSQL
func ConnectDB(dsn string, logger *zap.Logger) (*DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	logger.Info("Successfully connected to PostgreSQL")

	return &DB{
		conn:   conn,
		logger: logger,
	}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// RunMigrations creates the necessary database tables
func (db *DB) RunMigrations() error {
	// Create table
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS predictions (
		id SERIAL PRIMARY KEY,
		input JSONB NOT NULL,
		result DOUBLE PRECISION NOT NULL,
		input_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.conn.Exec(createTableQuery)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Create indexes
	indexQueries := []string{
		`CREATE INDEX IF NOT EXISTS idx_input_hash ON predictions(input_hash);`,
		`CREATE INDEX IF NOT EXISTS idx_created_at ON predictions(created_at DESC);`,
	}

	for _, query := range indexQueries {
		_, err := db.conn.Exec(query)
		if err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	db.logger.Info("Database migrations completed successfully")
	return nil
}

// InsertPrediction stores a prediction in the database
func (db *DB) InsertPrediction(input []float64, result float64, inputHash string) error {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	query := `
		INSERT INTO predictions (input, result, input_hash)
		VALUES ($1, $2, $3)
	`

	_, err = db.conn.Exec(query, inputJSON, result, inputHash)
	if err != nil {
		return fmt.Errorf("failed to insert prediction: %w", err)
	}

	db.logger.Debug("Prediction inserted successfully",
		zap.String("input_hash", inputHash),
		zap.Float64("result", result))

	return nil
}

// GetPredictionHistory retrieves paginated prediction history
func (db *DB) GetPredictionHistory(page, limit int) ([]Prediction, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	query := `
		SELECT id, input, result, input_hash, created_at
		FROM predictions
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := db.conn.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query predictions: %w", err)
	}
	defer rows.Close()

	var predictions []Prediction
	for rows.Next() {
		var p Prediction
		err := rows.Scan(&p.ID, &p.Input, &p.Result, &p.InputHash, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan prediction: %w", err)
		}
		predictions = append(predictions, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating predictions: %w", err)
	}

	db.logger.Debug("Retrieved prediction history",
		zap.Int("page", page),
		zap.Int("limit", limit),
		zap.Int("count", len(predictions)))

	return predictions, nil
}

// GetPredictionCount returns the total number of predictions
func (db *DB) GetPredictionCount() (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM predictions`
	err := db.conn.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count predictions: %w", err)
	}
	return count, nil
}

// GetPredictionByHash retrieves a prediction by its input hash
func (db *DB) GetPredictionByHash(inputHash string) (*Prediction, error) {
	query := `
		SELECT id, input, result, input_hash, created_at
		FROM predictions
		WHERE input_hash = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	var p Prediction
	err := db.conn.QueryRow(query, inputHash).Scan(
		&p.ID, &p.Input, &p.Result, &p.InputHash, &p.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get prediction by hash: %w", err)
	}

	return &p, nil
}

// HealthCheck verifies the database connection is healthy
func (db *DB) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := db.conn.PingContext(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}
