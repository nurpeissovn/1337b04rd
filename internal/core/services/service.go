package services

import (
	"board/internal/core/ports"
)

type service struct {
	Repo ports.PostRepo
}

func NewService(repo ports.PostRepo) *service {
	return &service{Repo: repo}
}

func (s *service) GetAllPost() {
	data, err := s.Repo.GetAllPost()
	
}
