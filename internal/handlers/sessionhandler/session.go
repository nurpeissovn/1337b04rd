package sessionhandler

import (
	"net/http"
	"time"

	"board/internal/core/ports"

	"github.com/google/uuid"
)

type Session struct {
	SessionService ports.PostService
}

func NewSession(s ports.PostService) *Session {
	return &Session{SessionService: s}
}

func (S *Session) SetCookie(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		var userID string
		if err != nil || cookie == nil || cookie.Value == "" {
			userID = uuid.New().String()
			http.SetCookie(w, &http.Cookie{
				Name:     "user_id",
				Value:    userID,
				Path:     "/",
				HttpOnly: true,
				Expires:  time.Now().Add(time.Hour * 24 * 7),
			})

		} else {
			dbValue, err := S.SessionService.GetSession(cookie.Value)
			if err != nil || dbValue.CookieValue != cookie.Value {
				userID = uuid.New().String()
				http.SetCookie(w, &http.Cookie{
					Name:     "user_id",
					Value:    userID,
					Path:     "/",
					HttpOnly: true,
					Expires:  time.Now().Add(time.Hour * 24 * 7),
				})
				S.SessionService.SetAvatar(userID, cookie.Expires)
			}

		}
		next.ServeHTTP(w, r)
	})
}
