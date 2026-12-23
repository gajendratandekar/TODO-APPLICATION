package endpoint

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/go-kit/kit/endpoint"
	"go.opentelemetry.io/otel/trace"

	"github.com/gajendratandekar/fde-todo-app/services/todo/store"
)

// requestsPerMinute is how many requests one user may make in one window.
const requestsPerMinute = 60

// RateLimitedError means the user made too many requests.
type RateLimitedError struct {
	// RetryAfter is how long until the user may try again.
	RetryAfter time.Duration
}

func (RateLimitedError) Error() string { return "too many requests, try again later" }

// rateLimit refuses a user's requests after requestsPerMinute. It lets every
// request through when Valkey cannot be reached. It must come after
// authenticate, which says who the user is.
func rateLimit(limiter *store.Limiter, logger *log.Logger) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			// A child of the request span, made by the same tracer provider.
			_, span := trace.SpanFromContext(ctx).TracerProvider().Tracer("todo").Start(ctx, "rate limit check")
			count, left, err := limiter.Count(ctx, userID(ctx))
			span.End()
			switch {
			case errors.Is(err, context.Canceled):
				// The client went away; this says nothing about Valkey.
			case err != nil:
				logger.Printf("warning=%q error=%q", "rate limit skipped, Valkey is unavailable", err)
			case count > requestsPerMinute:
				return nil, RateLimitedError{RetryAfter: left}
			}
			return next(ctx, request)
		}
	}
}
