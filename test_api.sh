#!/bin/bash

# Test script for ML Prediction API

BASE_URL="http://localhost:8080"

echo "Testing ML Prediction API..."
echo "=============================="

# Test 1: Health Check
echo -e "\n1. Testing Health Endpoint..."
curl -s "$BASE_URL/health" | jq .

# Test 2: Prediction
echo -e "\n2. Testing Prediction Endpoint..."
curl -s -X POST "$BASE_URL/predict" \
  -H "Content-Type: application/json" \
  -d '{"features": [1.0, 2.0, 3.0, 4.0]}' | jq .

# Test 3: Another Prediction (should be cached)
echo -e "\n3. Testing Cached Prediction..."
curl -s -X POST "$BASE_URL/predict" \
  -H "Content-Type: application/json" \
  -d '{"features": [1.0, 2.0, 3.0, 4.0]}' | jq .

# Test 4: Different Prediction
echo -e "\n4. Testing Different Prediction..."
curl -s -X POST "$BASE_URL/predict" \
  -H "Content-Type: application/json" \
  -d '{"features": [5.0, 6.0, 7.0, 8.0]}' | jq .

# Test 5: History
echo -e "\n5. Testing History Endpoint..."
curl -s "$BASE_URL/history?page=1&limit=5" | jq .

# Test 6: Metrics
echo -e "\n6. Testing Metrics Endpoint..."
curl -s "$BASE_URL/metrics" | jq .

echo -e "\n=============================="
echo "All tests completed!"

