package service

import (
	"context"
	"fmt"

	"github.com/arsyakaukabi/ai-cad/internal/client/ollama"
)

type LLMService struct {
	client *ollama.Client
	model  string
}

func NewLLMService(client *ollama.Client, model string) *LLMService {
	return &LLMService{
		client: client,
		model:  model,
	}
}

func (s *LLMService) Generate(ctx context.Context, prompt string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}

	response, err := s.client.Generate(ctx, s.model, prompt)
	if err != nil {
		return "", err
	}

	return response, nil
}
