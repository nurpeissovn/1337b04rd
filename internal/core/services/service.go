package services

import (
	"log"
	"strconv"
	"time"

	"board/internal/core/domain"
	"board/internal/core/ports"
)

type service struct {
	Repo       ports.PostRepo
	Rds        ports.Session
	Mc         ports.McClient
	BucketName string
}

func NewService(mc ports.McClient, rds ports.Session, repo ports.PostRepo, Bucket string) *service {
	return &service{Repo: repo, Rds: rds, Mc: mc, BucketName: Bucket}
}

func (s *service) GetAllPost() ([]domain.Post, error) {
	return s.Repo.GetAllPost()
}

func (s *service) GetPostID(PostID string) (domain.Post, error) {
	return s.Repo.GetPostID(PostID)
}

func (s *service) WritePost(post domain.Post) error {

	return s.Repo.WritePost(post)
}

func (s *service) WriteFile(file domain.File) (domain.File, error) {
	return s.Mc.CreateFile(s.BucketName, file)
}

func (s *service) Writecomments(comment domain.Comment) error {
	return s.Repo.Writecomments(comment)
}

func (s *service) GetSession(CookieValue string) (domain.Session, error) {
	return s.Repo.GetSession(CookieValue)
}

func (s *service) SetAvatar(cookie string, date time.Time) (domain.Session, error) {
	var character domain.Session
	err, isNotEmpty := s.Rds.SaveCharacters()
	if err == nil || isNotEmpty {
		for i := 1; i < 827; i++ {
			rMorty, err := s.Rds.ReadCharacters(strconv.Itoa(i))
			if err != nil && err.Error() == "redis: nil" {
				continue
			}
			s.Rds.DeleteCharacters(strconv.Itoa(i))
			character.UserAvatar = rMorty.Avatar
			character.CookieValue = cookie
			character.ExpiryDate = date
			character.UserName = rMorty.Name
			err = s.Repo.WriteSession(character)
			if err != nil {
				return domain.Session{}, err
			}
			break

		}
	}
	return domain.Session{}, nil
}

func (s *service) GetArchivedPosts() ([]domain.Post, error) {
	return s.Repo.ArchivedPosts()
}

func (s *service) CleanUpTicker() {
	ticker := time.NewTicker(time.Minute * 1)
	go func() {
		for range ticker.C {
			err := s.Repo.UpdatePost()
			if err != nil {
				log.Println(err)
			}
		}
	}()
}
