package ports

import (
	"time"

	"board/internal/core/domain"
)

type PostService interface {
	GetAllPost() ([]domain.Post, error)
	WritePost(domain.Post) error
	GetSession(string) (domain.Session, error)
	SetAvatar(string, time.Time) (domain.Session, error)
	GetPostID(PostID string) (domain.Post, error)
	Writecomments(domain.Comment) error
}

type PostRepo interface {
	GetAllPost() ([]domain.Post, error)
	WritePost(domain.Post) error
	GetSession(string) (domain.Session, error)
	WriteSession(domain.Session) error
	GetPostID(PostID string) (domain.Post, error)
	Writecomments(domain.Comment) error
}

type Session interface {
	SaveCharacters() (error, bool)
	ReadCharacters(string) (domain.RickyMorty, error)
	DeleteCharacters(string) error
}
