package model

import (
	"testing"
)

func TestLoadModel(t *testing.T) {
	model, err := LoadModel()
	if err != nil {
		t.Fatalf("Failed to load model: %v", err)
	}

	if model == nil {
		t.Fatal("Model is nil")
	}

	if len(model.Weights) == 0 {
		t.Error("Model weights are empty")
	}
}

func TestPredict(t *testing.T) {
	model, _ := LoadModel()

	tests := []struct {
		name        string
		input       PredictionInput
		expectError bool
	}{
		{
			name: "Valid input",
			input: PredictionInput{
				Features: []float64{1.0, 2.0, 3.0, 4.0},
			},
			expectError: false,
		},
		{
			name: "Empty features",
			input: PredictionInput{
				Features: []float64{},
			},
			expectError: true,
		},
		{
			name: "Wrong number of features",
			input: PredictionInput{
				Features: []float64{1.0, 2.0},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := model.Predict(tt.input)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result == nil {
					t.Error("Result is nil")
				}
				if result.InputHash == "" {
					t.Error("Input hash is empty")
				}
			}
		})
	}
}

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name        string
		input       PredictionInput
		expectError bool
	}{
		{
			name: "Valid input",
			input: PredictionInput{
				Features: []float64{1.0, 2.0, 3.0},
			},
			expectError: false,
		},
		{
			name: "Empty features",
			input: PredictionInput{
				Features: []float64{},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInput(tt.input)
			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestGenerateInputHash(t *testing.T) {
	model, _ := LoadModel()

	features1 := []float64{1.0, 2.0, 3.0, 4.0}
	features2 := []float64{1.0, 2.0, 3.0, 4.0}
	features3 := []float64{5.0, 6.0, 7.0, 8.0}

	hash1 := model.generateInputHash(features1)
	hash2 := model.generateInputHash(features2)
	hash3 := model.generateInputHash(features3)

	// Same input should produce same hash
	if hash1 != hash2 {
		t.Error("Same inputs produced different hashes")
	}

	// Different input should produce different hash
	if hash1 == hash3 {
		t.Error("Different inputs produced same hash")
	}
}

func BenchmarkPredict(b *testing.B) {
	model, _ := LoadModel()
	input := PredictionInput{
		Features: []float64{1.0, 2.0, 3.0, 4.0},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = model.Predict(input)
	}
}

