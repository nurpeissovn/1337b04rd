package handlers

import (
	"html/template"
	"net/http"

	"board/internal/core/ports"
	
)

type httpHandler struct {
	PostService ports.PostService
}

func NewHandler(postService ports.PostService) *httpHandler {
	return &httpHandler{PostService: postService}
}

func (h *httpHandler) GetPostHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/catalog.html")
	
	

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
