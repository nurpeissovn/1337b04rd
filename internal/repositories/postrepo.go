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

	data, err := p.Db.Query("Select postId,title,createdAt")
	if err != nil {
		return nil, err
	}
	for data.Next() {
		var post domain.Post
		err := data.Scan(&post.PostId, &post.Title, &post.DataTime)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (p *postRepo) WritePost(post domain.Post) error {
	var post_id string
	fmt.Println(post.UserName, post.Content, post.PostId, post.DataTime)
	err := p.Db.QueryRow("Insert into posts(user_name,content,post_id,created_at) values ($1,$2,$3,$4) RETURNING post_id", post.UserName, post.Content, post.PostId, post.DataTime).Scan(&post_id)
	if err != nil {
		fmt.Println("check")
		return err
	}
	fmt.Println(post_id)
	return nil
}
