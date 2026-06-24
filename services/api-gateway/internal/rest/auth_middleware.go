package rest

import (
	"api-gateway/internal/auth"
	"context"
	// "log"
	"net/http"
	"strings"
)

type AuthMiddleware struct {
	authClient *auth.Client
}

func NewAuthMiddleware(authClient *auth.Client) *AuthMiddleware {
	return &AuthMiddleware{authClient: authClient}
}

type claimsKeyType struct{}

var claimsKey = claimsKeyType{}

// middleware для проверки JWT
func (am *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}
		
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			http.Error(w, "Invalid token format", http.StatusUnauthorized)
			return
		}

		claims, err := am.authClient.ValidateToken(r.Context(), tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		
		ctx := context.WithValue(r.Context(), claimsKey, claims)
		
		r.Header.Del("X-User-ID")
		r.Header.Set("X-User-ID", claims.UserID)
		
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// middleware для проверки роли пользователя
func (am *AuthMiddleware) RequireRole(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	
			claims, ok := r.Context().Value(claimsKey).(*auth.Claims)
			if !ok {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			
			
			if claims.Role != requiredRole {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}