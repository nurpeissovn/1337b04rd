package sessionhandler

import (
	"fmt"
	"net/http"
	"time"

	"board/internal/core/ports"

	"github.com/google/uuid"
)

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
		if err != nil || cookie == nil || cookie.Value == "" {
			userID = uuid.New().String()
			http.SetCookie(w, &http.Cookie{
				Name:     "user_id",
				Value:    userID,
				Path:     "/",
				HttpOnly: true,
				Expires:  time.Now().Add(time.Hour * 24 * 7),
			})
			fmt.Println(userID)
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
				fmt.Println("session refreshed: ", userID)
				fmt.Println("Expires at (local):", time.Now().Add(time.Hour*24*7))
				S.SessionService.SetAvatar(userID, cookie.Expires)
			}

		}
		next.ServeHTTP(w, r)
	})
}
