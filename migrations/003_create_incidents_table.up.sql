-- Create incidents table for DevOps log analysis
CREATE TABLE IF NOT EXISTS incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pod_name VARCHAR(255) NOT NULL,
    namespace VARCHAR(255) NOT NULL DEFAULT 'default',
    error_type VARCHAR(100),
    severity VARCHAR(20) NOT NULL DEFAULT 'warning',
    log_snippet TEXT,
    summary TEXT,
    root_cause TEXT,
    impact TEXT,
    suggested_fix TEXT,
    confidence FLOAT DEFAULT 0.0,
    embedding vector(768),
    metadata JSONB DEFAULT '{}'::jsonb,
    source VARCHAR(50) DEFAULT 'manual',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- Indexes for fast querying
CREATE INDEX IF NOT EXISTS incidents_pod_name_idx ON incidents(pod_name);
CREATE INDEX IF NOT EXISTS incidents_namespace_idx ON incidents(namespace);
CREATE INDEX IF NOT EXISTS incidents_error_type_idx ON incidents(error_type);
CREATE INDEX IF NOT EXISTS incidents_severity_idx ON incidents(severity);
CREATE INDEX IF NOT EXISTS incidents_created_at_idx ON incidents(created_at DESC);
CREATE INDEX IF NOT EXISTS incidents_namespace_pod_idx ON incidents(namespace, pod_name);

-- HNSW index for vector similarity search
CREATE INDEX IF NOT EXISTS incidents_embedding_idx ON incidents
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);
