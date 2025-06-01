package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"board/internal/core/domain"
	"board/internal/core/ports"
)

type httpHandler struct {
	PostService ports.PostService
	Domain      domain.Post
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

func (h *httpHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/create-post.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	tmpl.Execute(w, nil)
}

func (h *httpHandler) SubmitPost(w http.ResponseWriter, r *http.Request) {
	var post domain.Post
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Failed to parse", http.StatusBadRequest)
	}
	h.Domain.PostId = r.FormValue("post_id")
	h.Domain.UserName = r.FormValue("name")
	h.Domain.Content = r.FormValue("comment")
	h.Domain.DataTime = time.Now()
	fmt.Println(r.FormValue("post_id"), r.FormValue("name"), r.FormValue("comment"))
	h.PostService.WritePost(post)

	http.Redirect(w, r, "/catalog", http.StatusSeeOther)

	// tmpl.Execute(w, nil)
}
