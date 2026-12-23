// Package endpoint turns each service operation into a go-kit endpoint.
package endpoint

import (
	"context"
	"log"

	"github.com/go-kit/kit/endpoint"

	"github.com/gajendratandekar/fde-todo-app/services/todo/api"
	"github.com/gajendratandekar/fde-todo-app/services/todo/service"
	"github.com/gajendratandekar/fde-todo-app/services/todo/store"
)

// Set holds the endpoints of the todo service.
type Set struct {
	Create endpoint.Endpoint
	Get    endpoint.Endpoint
	List   endpoint.Endpoint
	Update endpoint.Endpoint
	Delete endpoint.Endpoint
	Health endpoint.Endpoint
}

// New returns the endpoints of s. Tokens must be signed with secret.
func New(s *service.Service, limiter *store.Limiter, secret []byte, logger *log.Logger) Set {
	protect := func(name string, e endpoint.Endpoint) endpoint.Endpoint {
		return endpoint.Chain(logErrors(logger, name), authenticate(secret), rateLimit(limiter, logger), rejectUnreadable)(e)
	}
	return Set{
		Create: protect("create", create(s)),
		Get:    protect("get", get(s)),
		List:   protect("list", list(s)),
		Update: protect("update", update(s)),
		Delete: protect("delete", remove(s)),
		Health: health(s, limiter, logger),
	}
}

// logErrors logs why a request failed. It never logs the request or the token.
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

func toAPI(t store.Todo) api.Todo {
	return api.Todo{
		Id:          t.ID,
		UserId:      t.UserID,
		Title:       t.Title,
		Description: t.Description,
		Status:      api.Status(t.Status),
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func create(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(api.CreateTodoRequest)
		description := ""
		if req.Description != nil {
			description = *req.Description
		}
		todo, err := s.Create(ctx, userID(ctx), req.Title, description, (*string)(req.Status))
		if err != nil {
			return nil, err
		}
		return toAPI(todo), nil
	}
}

// rejectUnreadable fails a request that transport could not read. Transport
// passes the reason on as the request, so that the token is checked first.
func rejectUnreadable(next endpoint.Endpoint) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		if err, unreadable := request.(error); unreadable {
			return nil, err
		}
		return next(ctx, request)
	}
}

// get takes the id of the todo as its request.
func get(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		todo, err := s.Get(ctx, userID(ctx), request.(string))
		if err != nil {
			return nil, err
		}
		return toAPI(todo), nil
	}
}

func list(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(api.ListTodosParams)
		todos, err := s.List(ctx, userID(ctx), (*string)(req.Status), req.Limit, req.Offset)
		if err != nil {
			return nil, err
		}
		response := []api.Todo{}
		for _, todo := range todos {
			response = append(response, toAPI(todo))
		}
		return response, nil
	}
}

// UpdateRequest is the id from the path and the body of an update.
type UpdateRequest struct {
	ID   string
	Body api.UpdateTodoRequest
}

func update(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req := request.(UpdateRequest)
		todo, err := s.Update(ctx, userID(ctx), req.ID, store.Change{
			Title:       req.Body.Title,
			Description: req.Body.Description,
			Status:      (*string)(req.Body.Status),
		})
		if err != nil {
			return nil, err
		}
		return toAPI(todo), nil
	}
}

// remove is the delete endpoint. It takes the id of the todo as its request.
func remove(s *service.Service) endpoint.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		return nil, s.Delete(ctx, userID(ctx), request.(string))
	}
}

// health does not fail when a part is down: that is an answer too, so the cause
// is logged here instead of by logErrors.
func health(s *service.Service, limiter *store.Limiter, logger *log.Logger) endpoint.Endpoint {
	check := func(part string, err error) api.HealthStatus {
		if err != nil {
			logger.Printf("endpoint=health part=%s error=%q", part, err)
			return api.Unavailable
		}
		return api.Ok
	}
	return func(ctx context.Context, _ any) (any, error) {
		var response api.Health
		response.Checks.Sqlite = check("sqlite", s.Health(ctx))
		response.Checks.Valkey = check("valkey", limiter.Ping(ctx))
		response.Status = api.Ok
		if response.Checks.Sqlite != api.Ok || response.Checks.Valkey != api.Ok {
			response.Status = api.Unavailable
		}
		return response, nil
	}
}
