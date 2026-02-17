package service

import (
	"context"
	"fmt"

	"github.com/arsyakaukabi/ai-cad/internal/client/ollama"
)

type EmbeddingService struct {
	client *ollama.Client
	model  string
}

func NewEmbeddingService(client *ollama.Client, model string) *EmbeddingService {
	return &EmbeddingService{
		client: client,
		model:  model,
	}
}

func (s *EmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float64, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	embedding, err := s.client.GenerateEmbedding(ctx, s.model, text)
	if err != nil {
		return nil, err
	}

	return embedding, nil
}

// Health checks if Ollama service is reachable
func (s *EmbeddingService) Health(ctx context.Context) error {
	return s.client.Health(ctx)
}
