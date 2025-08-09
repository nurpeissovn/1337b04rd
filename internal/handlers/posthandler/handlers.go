package posthandler

import (
	"html/template"
	"io"
	"net/http"
	"strconv"
	"time"

	"board/internal/core/domain"
	"board/internal/core/ports"
)

type HttpHandler struct {
	PostService ports.PostService
}

var TempPostID string

func NewHandler(postService ports.PostService) *HttpHandler {
	return &HttpHandler{PostService: postService}
}

func (h *HttpHandler) GetPostHandler(w http.ResponseWriter, r *http.Request) {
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

	tmpl.Execute(w, data)
}

func (h *HttpHandler) PostHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.PostService.GetPostID(r.PathValue("PostID"))
	TempPostID = r.PathValue("PostID") // osyny bir tekseru kerek senimdilik jagynan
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

func (h *HttpHandler) ArchivePost(w http.ResponseWriter, r *http.Request) {
	data, err := h.PostService.GetArchivedPosts()

	tmpl, err := template.ParseFiles("templates/archive.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func (h *HttpHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/create-post.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	tmpl.Execute(w, nil)
}

func (h *HttpHandler) SubmitPost(w http.ResponseWriter, r *http.Request) {
	var post domain.Post
	var file domain.File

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
	post.Title = r.FormValue("name")
	post.Content = r.FormValue("comment")
	post.DataTime = time.Now()
	post.UserName = CookieData.UserName
	post.UserAvatar = CookieData.UserAvatar

	fileData, fileHeader, err := r.FormFile("file")

	if err == nil {

		defer fileData.Close()
		data, err := io.ReadAll(fileData)
		if err != nil {
			http.Error(w, "Failed to read uploaded file", http.StatusInternalServerError)
			return
		}
		file.FileName = fileHeader.Filename
		file.Data = data
		fileLink, err := h.PostService.WriteFile(file)
		if err != nil {
			http.Error(w, "File upload failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		post.ImageLink = fileLink.ImageLink

	}
	if err := h.PostService.WritePost(post); err != nil {
		http.Error(w, "Failed to save post: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}

func (h *HttpHandler) SubmitComment(w http.ResponseWriter, r *http.Request) {
	var comment domain.Comment
	postID, _ := strconv.Atoi(TempPostID)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Failed to parse", http.StatusBadRequest)
	}
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Error(w, "Failed to parse", http.StatusBadRequest)
	}
	CookieData, err := h.PostService.GetSession(cookie.Value)
	if err != nil {
		http.Error(w, "Failed to parse", http.StatusBadRequest)
	}
	comment.UserName = CookieData.UserName
	comment.UserAvatar = CookieData.UserAvatar

	comment.Content = r.FormValue("comment")
	comment.PostID = postID
	parentStr := r.FormValue("parent_id")
	if parentStr != "" {
		parentID, err := strconv.Atoi(parentStr)
		if err == nil {
			comment.ParentID = &parentID
		}
	}

	h.PostService.Writecomments(comment)
	http.Redirect(w, r, "/post/"+TempPostID, http.StatusSeeOther)
}

func (h *HttpHandler) Archive(w http.ResponseWriter, r *http.Request) {
	data, err := h.PostService.GetPostID(r.PathValue("PostID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("templates/archive-post.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	tmpl.Execute(w, data)
}
