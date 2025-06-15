package posthandler

import (
	"html/template"
	"net/http"
	"time"

	"board/internal/core/domain"
	"board/internal/core/ports"
)

type httpHandler struct {
	PostService ports.PostService
}

func NewHandler(postService ports.PostService) *httpHandler {
	return &httpHandler{PostService: postService}
}

func (h *httpHandler) GetPostHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.PostService.GetAllPost()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("templates/catalog.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// fmt.Println(data)
	tmpl.Execute(w, data)
}

func (h *httpHandler) PostHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.PostService.GetPostID(r.PathValue("PostID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("templates/post.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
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
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	CookieData, err := h.PostService.GetSession(cookie.Value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	// post.PostID = r.FormValue("post_id")
	post.Title = r.FormValue("name")
	post.Content = r.FormValue("comment")
	post.DataTime = time.Now()
	post.UserName = CookieData.UserName
	post.UserAvatar = CookieData.UserAvatar
	h.PostService.WritePost(post)

	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (h *httpHandler) Archive(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/archive-post.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	tmpl.Execute(w, nil)
}
