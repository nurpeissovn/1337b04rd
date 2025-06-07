package sessionhandler

import (
	"net/http"
	"time"

	"board/internal/core/ports"

	"github.com/google/uuid"
)

// type contextKey string

// var userIDKey contextKey = "userID"

type session struct {
	SessionService ports.PostService
}

func NewSession(s ports.PostService) *session {
	return &session{SessionService: s}
}

func (S *session) SetCookie(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		var userID string
		dbValue, _ := S.SessionService.GetSession(cookie.Value)
		if err != nil || cookie.Value == "" || cookie.Value != dbValue.CookieValue {
			userID = uuid.New().String()
			http.SetCookie(w, &http.Cookie{
				Name:     "user_id",
				Value:    userID,
				Path:     "/",
				HttpOnly: true,
				Expires:  time.Now().Add(time.Hour * 24 * 7),
			})

		} else {
			// userID = cookie.Value
		}
		// ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r)
	})
}
