package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/example/gokit-microservice/internal/service"
)

// Endpoints holds all go-kit endpoints
type Endpoints struct {
	ChatCompletionEndpoint endpoint.Endpoint
}

// MakeEndpoints creates all endpoints for the service
func MakeEndpoints(svc service.Service) Endpoints {
	return Endpoints{
		ChatCompletionEndpoint: makeChatCompletionEndpoint(svc),
	}
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model,omitempty"`
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	Response string `json:"response,omitempty"`
	Error    string `json:"error,omitempty"`
}

func makeChatCompletionEndpoint(svc service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ChatCompletionRequest)
		response, err := svc.ChatCompletion(ctx, req.Prompt, req.Model)
		if err != nil {
			return ChatCompletionResponse{Error: err.Error()}, nil
		}
		return ChatCompletionResponse{Response: response}, nil
	}
}
