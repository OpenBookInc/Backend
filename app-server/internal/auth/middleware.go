package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/openbook/shared/utils"
)

type contextKey string

const userIDKey contextKey = "userID"

// Middleware validates a Supabase JWT from the Authorization header.
// The JWT is verified using asymmetric keys fetched from the Supabase JWKS endpoint.
func Middleware(keyFunc jwt.Keyfunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				http.Error(w, `{"error":"invalid authorization format"}`, http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(tokenString, keyFunc)
			if err != nil || !token.Valid {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, `{"error":"invalid token claims"}`, http.StatusUnauthorized)
				return
			}

			sub, err := claims.GetSubject()
			if err != nil || sub == "" {
				http.Error(w, `{"error":"missing subject in token"}`, http.StatusUnauthorized)
				return
			}

			userID, err := utils.ParseUUID(sub)
			if err != nil {
				http.Error(w, `{"error":"invalid user id in token"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext extracts the user ID set by the auth middleware.
func UserIDFromContext(ctx context.Context) utils.UUID {
	if v, ok := ctx.Value(userIDKey).(utils.UUID); ok {
		return v
	}
	return utils.UUID{}
}

// ValidateToken parses and validates a Supabase JWT, returning the user ID.
// Used by the WebSocket upgrade handler where the token comes from a query param.
func ValidateToken(tokenString string, keyFunc jwt.Keyfunc) (utils.UUID, error) {
	token, err := jwt.Parse(tokenString, keyFunc)
	if err != nil || !token.Valid {
		return utils.UUID{}, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return utils.UUID{}, jwt.ErrTokenInvalidClaims
	}

	sub, err := claims.GetSubject()
	if err != nil || sub == "" {
		return utils.UUID{}, jwt.ErrTokenInvalidClaims
	}

	userID, err := utils.ParseUUID(sub)
	if err != nil {
		return utils.UUID{}, err
	}

	return userID, nil
}
