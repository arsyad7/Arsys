-- Create code_chunks table for codebase RAG
CREATE TABLE IF NOT EXISTS code_chunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    repo_name VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    language VARCHAR(50) NOT NULL,
    chunk_type VARCHAR(20) NOT NULL,
    chunk_name VARCHAR(255),
    chunk_text TEXT NOT NULL,
    start_line INT NOT NULL DEFAULT 0,
    end_line INT NOT NULL DEFAULT 0,
    embedding vector(768),
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for querying
CREATE INDEX IF NOT EXISTS code_chunks_repo_name_idx ON code_chunks(repo_name);
CREATE INDEX IF NOT EXISTS code_chunks_file_path_idx ON code_chunks(file_path);
CREATE INDEX IF NOT EXISTS code_chunks_language_idx ON code_chunks(language);
CREATE INDEX IF NOT EXISTS code_chunks_chunk_type_idx ON code_chunks(chunk_type);
CREATE INDEX IF NOT EXISTS code_chunks_repo_file_idx ON code_chunks(repo_name, file_path);
CREATE INDEX IF NOT EXISTS code_chunks_metadata_idx ON code_chunks USING gin(metadata);
CREATE INDEX IF NOT EXISTS code_chunks_created_at_idx ON code_chunks(created_at DESC);

-- HNSW index for vector similarity search
CREATE INDEX IF NOT EXISTS code_chunks_embedding_idx ON code_chunks
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);
