-- Create HNSW index for vector similarity search
-- m = 16: Number of connections per layer (higher = better recall, more memory)
-- ef_construction = 64: Size of dynamic candidate list (higher = better index quality)
CREATE INDEX IF NOT EXISTS documents_embedding_idx
ON documents
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);
