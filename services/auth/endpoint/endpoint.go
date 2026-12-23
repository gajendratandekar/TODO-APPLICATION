// Package endpoint turns each service operation into a go-kit endpoint.
package endpoint

import (
	"context"
	"log"

	"github.com/go-kit/kit/endpoint"

	"github.com/gajendratandekar/fde-todo-app/services/auth/api"
	"github.com/gajendratandekar/fde-todo-app/services/auth/service"
)

// Set holds the endpoints of the auth service.
type Set struct {
	Register endpoint.Endpoint
	Login    endpoint.Endpoint
	Health   endpoint.Endpoint
}

// New returns the endpoints of s, each one logging its errors to logger.
func New(s *service.Service, logger *log.Logger) Set {
	return Set{
		Register: logErrors(logger, "register")(register(s)),
		Login:    logErrors(logger, "login")(login(s)),
		Health:   health(s, logger),
	}
}

// logErrors logs why a request failed. It never logs the request, which holds
// the password.
func logErrors(logger *log.Logger, name string) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			response, err := next(ctx, request)
			if err != nil {
				logger.Printf("endpoint=%s error=%q", name, err)
			}
			return response, err
		}
	}
}

func register(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(api.RegisterRequest)
		user, err := s.Register(ctx, req.Email, req.Password)
		if err != nil {
			return nil, err
		}
		return api.User{Id: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}, nil
	}
}

func login(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(api.LoginRequest)
		token, err := s.Login(ctx, req.Email, req.Password)
		if err != nil {
			return nil, err
		}
		return api.TokenResponse{
			AccessToken: token,
			TokenType:   "Bearer",
			ExpiresIn:   int(service.TokenLifetime.Seconds()),
		}, nil
	}
}

// health does not fail when the database is down: that is an answer too, so the
// cause is logged here instead of by logErrors.
func health(s *service.Service, logger *log.Logger) endpoint.Endpoint {
	return func(ctx context.Context, _ any) (any, error) {
		var response api.Health
		response.Status, response.Checks.Sqlite = api.HealthStatusOk, api.HealthChecksSqliteOk
		if err := s.Health(ctx); err != nil {
			logger.Printf("endpoint=health error=%q", err)
			response.Status, response.Checks.Sqlite = api.HealthStatusUnavailable, api.HealthChecksSqliteUnavailable
		}
		return response, nil
	}
}
