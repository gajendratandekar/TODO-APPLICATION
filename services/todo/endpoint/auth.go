package endpoint

import (
	"context"
	"errors"
	"strings"

	"github.com/go-kit/kit/endpoint"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/golang-jwt/jwt/v5"
)

// ErrUnauthorized means the token is missing, invalid or expired.
var ErrUnauthorized = errors.New("a valid token is required")

type userIDKey struct{}

// userID is the id of the logged-in user, put in ctx by authenticate.
func userID(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey{}).(string)
	return id
}

// authenticate only lets requests with a token signed with secret through. It
// reads the Authorization header that go-kit puts in the context.
func authenticate(secret []byte) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			header, _ := ctx.Value(httptransport.ContextKeyRequestAuthorization).(string)
			scheme, token, _ := strings.Cut(header, " ")
			claims := &jwt.RegisteredClaims{}
			_, err := jwt.ParseWithClaims(token, claims,
				func(*jwt.Token) (any, error) { return secret, nil },
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
				jwt.WithExpirationRequired())
			if !strings.EqualFold(scheme, "Bearer") || err != nil || claims.Subject == "" {
				return nil, ErrUnauthorized
			}
			return next(context.WithValue(ctx, userIDKey{}, claims.Subject), request)
		}
	}
}
