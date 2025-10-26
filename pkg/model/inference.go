package model

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// MLModel represents a simple linear regression model
type MLModel struct {
	Weights []float64
	Bias    float64
}

// PredictionInput represents the input features for prediction
type PredictionInput struct {
	Features []float64 `json:"features"`
}

// PredictionResult represents the output of a prediction
type PredictionResult struct {
	Value      float64 `json:"value"`
	InputHash  string  `json:"input_hash"`
	Confidence float64 `json:"confidence"`
}

// LoadModel initializes and returns a pre-trained model
// In a real scenario, this would load weights from a file or ONNX model
func LoadModel() (*MLModel, error) {
	// Simulated pre-trained linear regression model
	// Example: predicting house prices based on features like size, bedrooms, age
	model := &MLModel{
		Weights: []float64{0.5, 0.3, 0.2, 0.1}, // Coefficients for 4 features
		Bias:    10.0,                          // Intercept
	}
	return model, nil
}

// Predict performs inference on the input features
func (m *MLModel) Predict(input PredictionInput) (*PredictionResult, error) {
	if len(input.Features) == 0 {
		return nil, errors.New("features cannot be empty")
	}

	if len(input.Features) != len(m.Weights) {
		return nil, fmt.Errorf("expected %d features, got %d", len(m.Weights), len(input.Features))
	}

	// Compute prediction: y = w1*x1 + w2*x2 + ... + wn*xn + bias
	prediction := m.Bias
	for i, feature := range input.Features {
		prediction += m.Weights[i] * feature
	}

	// Calculate confidence (simplified - based on feature magnitude)
	confidence := m.calculateConfidence(input.Features)

	// Generate hash for caching
	inputHash := m.generateInputHash(input.Features)

	result := &PredictionResult{
		Value:      prediction,
		InputHash:  inputHash,
		Confidence: confidence,
	}

	return result, nil
}

// calculateConfidence computes a simple confidence score
func (m *MLModel) calculateConfidence(features []float64) float64 {
	// Simple heuristic: normalize based on feature variance
	sum := 0.0
	for _, f := range features {
		sum += f * f
	}
	variance := sum / float64(len(features))
	
	// Map variance to confidence (0-1 range)
	confidence := 1.0 / (1.0 + math.Exp(-variance/100.0))
	return math.Round(confidence*100) / 100 // Round to 2 decimal places
}

// generateInputHash creates a unique hash for the input features
func (m *MLModel) generateInputHash(features []float64) string {
	data, _ := json.Marshal(features)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash[:8]) // Use first 8 bytes for shorter hash
}

// ValidateInput checks if the input is valid for prediction
func ValidateInput(input PredictionInput) error {
	if len(input.Features) == 0 {
		return errors.New("features array cannot be empty")
	}

	for i, feature := range input.Features {
		if math.IsNaN(feature) || math.IsInf(feature, 0) {
			return fmt.Errorf("invalid feature at index %d: must be a valid number", i)
		}
	}

	return nil
}

