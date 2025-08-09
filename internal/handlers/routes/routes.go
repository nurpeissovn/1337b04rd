package routes

import (
	"board/internal/handlers/posthandler"
	"board/internal/handlers/sessionhandler"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux, handler *posthandler.HttpHandler, sessionHandler *sessionhandler.Session) {
	mux.Handle("/catalog", sessionHandler.SetCookie(http.HandlerFunc(handler.GetPostHandler)))

	mux.Handle("GET /create-post", sessionHandler.SetCookie(http.HandlerFunc(handler.CreatePost)))
	mux.Handle("GET /post/{PostID}", sessionHandler.SetCookie(http.HandlerFunc(handler.PostHandler)))

	mux.HandleFunc("POST /submit-post", handler.SubmitPost)
	mux.Handle("POST /submit-comment", sessionHandler.SetCookie(http.HandlerFunc(handler.SubmitComment)))

	mux.Handle("GET /archive", sessionHandler.SetCookie(http.HandlerFunc(handler.ArchivePost)))
	mux.Handle("GET /archive-post/{PostID}", sessionHandler.SetCookie(http.HandlerFunc(handler.Archive)))

}
