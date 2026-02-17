package ollama

import (
	"context"
	"fmt"
)

type EmbeddingRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type EmbeddingResponse struct {
	Embedding []float64 `json:"embedding"`
}

func (c *Client) GenerateEmbedding(ctx context.Context, model, text string) ([]float64, error) {
	req := EmbeddingRequest{
		Model:  model,
		Prompt: text,
	}

	var resp EmbeddingResponse
	if err := c.doRequest(ctx, "POST", "/api/embeddings", req, &resp); err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(resp.Embedding) == 0 {
		return nil, fmt.Errorf("received empty embedding from Ollama")
	}

	return resp.Embedding, nil
}
