package service

import (
	"context"
	"time"

	"github.com/go-kit/kit/log"
)

// LoggingMiddleware wraps a service with logging
type loggingMiddleware struct {
	logger log.Logger
	next   Service
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(logger log.Logger, svc Service) Service {
	return &loggingMiddleware{
		logger: logger,
		next:   svc,
	}
}

// ChatCompletion logs the request and response
func (mw *loggingMiddleware) ChatCompletion(ctx context.Context, prompt string, model string) (response string, err error) {
	defer func(begin time.Time) {
		mw.logger.Log(
			"method", "ChatCompletion",
			"prompt_length", len(prompt),
			"model", model,
			"response_length", len(response),
			"err", err,
			"took", time.Since(begin),
		)
	}(time.Now())

	return mw.next.ChatCompletion(ctx, prompt, model)
}
