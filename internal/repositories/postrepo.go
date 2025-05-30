package repositories

import (
	"database/sql"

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
