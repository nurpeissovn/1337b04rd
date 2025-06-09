package services

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"board/internal/core/domain"
	"board/internal/core/ports"
)

type service struct {
	Repo ports.PostRepo
	Rds  ports.Session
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

func (s *service) SetAvatar(cookie string) (domain.Session, error) {
	if s.Rds.SaveCharacters() == nil {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		character, err := s.Rds.ReadCharacters(strconv.Itoa(r.Intn(827)))
		if err != nil {
			return domain.Session{}, err
		}
		fmt.Println(character)
	}
	return domain.Session{}, nil
}
