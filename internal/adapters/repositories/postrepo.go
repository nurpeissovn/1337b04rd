package repositories

import (
	"database/sql"
	"fmt"

	"board/internal/core/domain"
)

type postRepo struct {
	Db *sql.DB
}

func NewDb(db *sql.DB) *postRepo {
	return &postRepo{Db: db}
}

func (p *postRepo) GetAllPost() ([]domain.Post, error) {
	var posts []domain.Post

	data, err := p.Db.Query("Select post_id,user_name,content,user_avatar, created_at from posts")
	if err != nil {
		return nil, err
	}
	for data.Next() {
		var post domain.Post
		err := data.Scan(&post.PostId, &post.UserName, &post.Content, &post.UserAvatar, &post.DataTime)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (p *postRepo) WritePost(post domain.Post) error {
	var post_id string
	err := p.Db.QueryRow("Insert into posts(user_name,content,post_id,User_avatar,created_at) values ($1,$2,$3,$4,$5) RETURNING post_id", post.UserName, post.Content, post.PostId, post.UserAvatar, post.DataTime).Scan(&post_id)
	if err != nil {
		return err
	}
	fmt.Println(post_id)
	return nil
}

func (p *postRepo) WriteSession(character domain.Session) error {
	err := p.Db.QueryRow("Insert into session(user_name,user_avatar,cookie_value,expiry_date) values ($1,$2,$3,$4)", character.UserName, character.UserAvatar, character.CookieValue, character.ExpiryDate).Scan()
	if err != nil {
		return err
	}

	return nil
}

func (p *postRepo) GetSession(CookieValue string) (domain.Session, error) {
	var session domain.Session

	data, err := p.Db.Query("select User_name,user_avatar,cookie_value ,expiry_date from session where cookie_value = $1 ", CookieValue)
	if err != nil {
		return domain.Session{}, err
	}
	for data.Next() {
		err := data.Scan(&session.UserName, &session.UserAvatar, &session.CookieValue, &session.ExpiryDate)
		if err != nil {
			return domain.Session{}, err
		}
	}

	return session, nil
}
