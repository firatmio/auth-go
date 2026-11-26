package middleware

import (
	"context"
	"main/handlers"
	"main/models"
	"net/http"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "Oturum açmanız gerekiyor", http.StatusUnauthorized)
			return
		}

		username, exists := handlers.Sessions[cookie.Value]
		if !exists {
			http.Error(w, "Oturum açmanız gerekiyor", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), models.UserContextKey, username)

		next(w, r.WithContext(ctx))
	}
}
