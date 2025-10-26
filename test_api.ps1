# PowerShell test script for ML Prediction API

$BASE_URL = "http://localhost:8080"

Write-Host "Testing ML Prediction API..." -ForegroundColor Green
Write-Host "==============================" -ForegroundColor Green

# Test 1: Health Check
Write-Host "`n1. Testing Health Endpoint..." -ForegroundColor Yellow
Invoke-RestMethod -Uri "$BASE_URL/health" -Method Get | ConvertTo-Json

# Test 2: Prediction
Write-Host "`n2. Testing Prediction Endpoint..." -ForegroundColor Yellow
$body = @{
    features = @(1.0, 2.0, 3.0, 4.0)
} | ConvertTo-Json

Invoke-RestMethod -Uri "$BASE_URL/predict" -Method Post -Body $body -ContentType "application/json" | ConvertTo-Json

# Test 3: Another Prediction (should be cached)
Write-Host "`n3. Testing Cached Prediction..." -ForegroundColor Yellow
Invoke-RestMethod -Uri "$BASE_URL/predict" -Method Post -Body $body -ContentType "application/json" | ConvertTo-Json

# Test 4: Different Prediction
Write-Host "`n4. Testing Different Prediction..." -ForegroundColor Yellow
$body2 = @{
    features = @(5.0, 6.0, 7.0, 8.0)
} | ConvertTo-Json

Invoke-RestMethod -Uri "$BASE_URL/predict" -Method Post -Body $body2 -ContentType "application/json" | ConvertTo-Json

# Test 5: History
Write-Host "`n5. Testing History Endpoint..." -ForegroundColor Yellow
Invoke-RestMethod -Uri "$BASE_URL/history?page=1&limit=5" -Method Get | ConvertTo-Json

# Test 6: Metrics
Write-Host "`n6. Testing Metrics Endpoint..." -ForegroundColor Yellow
Invoke-RestMethod -Uri "$BASE_URL/metrics" -Method Get | ConvertTo-Json

Write-Host "`n==============================" -ForegroundColor Green
Write-Host "All tests completed!" -ForegroundColor Green

