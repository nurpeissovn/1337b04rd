package ports

import "board/internal/core/domain"

type PostService interface {
	GetAllPost()
	WritePost(domain.Post) error
	GetSession(string) (domain.Session, error)
	SetAvatar(cookie string) (domain.Session, error) 
}

type PostRepo interface {
	GetAllPost() ([]domain.Post, error)
	WritePost(domain.Post) error
	GetSession(string) (domain.Session, error)
}

type Session interface {
	SaveCharacters() error
	ReadCharacters(string) (domain.RickyMorty, error)
	DeleteCharacters(string) error
}
