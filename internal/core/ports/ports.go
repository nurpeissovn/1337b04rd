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
	WriteFile(domain.File) (domain.File, error)
	CleanUpTicker()
	GetArchivedPosts() ([]domain.Post, error)
}

type PostRepo interface {
	GetAllPost() ([]domain.Post, error)
	WritePost(domain.Post) error
	GetSession(string) (domain.Session, error)
	WriteSession(domain.Session) error
	GetPostID(PostID string) (domain.Post, error)
	Writecomments(domain.Comment) error
	UpdatePost() error
	ArchivedPosts() ([]domain.Post, error)
}

type Session interface {
	SaveCharacters() (error, bool)
	ReadCharacters(string) (domain.RickyMorty, error)
	DeleteCharacters(string) error
}

type McClient interface {
	CreateBucket(string) error
	CreateFile(string, domain.File) (domain.File, error)
}
