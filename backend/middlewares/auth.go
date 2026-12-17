package middlewares

import (
	"context"
	"net/http"
	"strings"

	"pushservice/models"
	"pushservice/services"
)

type contextKey string

const authenticatedUserIDKey contextKey = "authenticatedUserID"
const authenticatedUserID contextKey = "authenticatedUser"

func RequireAuth(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ""
			if cookie, err := r.Cookie("Authorization"); err == nil {
				token = cookie.Value
			}
			if token == "" {
				authorization := r.Header.Get("Authorization")
				if strings.HasPrefix(authorization, "Bearer ") {
					token = strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
				}
			}

			userID, err := authService.UserIDFromToken(token)
			if err != nil {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			user, err := authService.FindUserByID(r.Context(), userID)
			if err != nil {
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), authenticatedUserIDKey, user.ID)
			ctx = context.WithValue(ctx, authenticatedUserID, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(authenticatedUserID).(*models.User)
	return user, ok
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(authenticatedUserIDKey).(int64)
	return userID, ok
}
