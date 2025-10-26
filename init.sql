-- Initialize database schema for ML Prediction API

-- Create predictions table
CREATE TABLE IF NOT EXISTS predictions (
    id SERIAL PRIMARY KEY,
    input JSONB NOT NULL,
    result DOUBLE PRECISION NOT NULL,
    input_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_input_hash ON predictions(input_hash);
CREATE INDEX IF NOT EXISTS idx_created_at ON predictions(created_at DESC);

-- Insert some sample data for testing (optional)
-- INSERT INTO predictions (input, result, input_hash) 
-- VALUES 
--   ('[1.0, 2.0, 3.0, 4.0]'::jsonb, 15.5, 'sample_hash_1'),
--   ('[2.0, 3.0, 4.0, 5.0]'::jsonb, 20.0, 'sample_hash_2');

