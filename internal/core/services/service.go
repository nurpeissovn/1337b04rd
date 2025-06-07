package services

import (
	"board/internal/core/domain"
	"board/internal/core/ports"
)

type service struct {
	Repo ports.PostRepo
}

func NewService(repo ports.PostRepo) *service {
	return &service{Repo: repo}
}

func (s *service) GetAllPost() {
	// data, err := s.Repo.GetAllPost()
}

func (s *service) WritePost(post domain.Post) error {
	return s.Repo.WritePost(post)
}

func (s *service) GetSession(UserID string) (domain.Session, error) {
	return s.Repo.GetSession(UserID)
}
