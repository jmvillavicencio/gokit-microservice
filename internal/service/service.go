package service

import (
	"context"

	"github.com/example/gokit-microservice/pkg/openai"
)

// Service defines the OpenAI service interface
type Service interface {
	ChatCompletion(ctx context.Context, prompt string, model string) (string, error)
}

// openaiService implements the Service interface
type openaiService struct {
	client *openai.Client
}

// NewService creates a new OpenAI service
func NewService(apiKey string) Service {
	return &openaiService{
		client: openai.NewClient(apiKey),
	}
}

// ChatCompletion processes a chat completion request
func (s *openaiService) ChatCompletion(ctx context.Context, prompt string, model string) (string, error) {
	return s.client.ChatCompletion(ctx, prompt, model)
}
