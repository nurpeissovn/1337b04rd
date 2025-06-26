package repositories

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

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

	data, err := p.Db.Query("Select post_id,user_name,content,user_avatar,image_link, created_at, title from posts")
	if err != nil {
		return nil, err
	}
	for data.Next() {
		var post domain.Post
		err := data.Scan(&post.PostID, &post.UserName, &post.Content, &post.UserAvatar, &post.ImageLink, &post.DataTime, &post.Title)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (p *postRepo) WritePost(post domain.Post) error {
	var post_id string
	err := p.Db.QueryRow("Insert into posts(user_name, title, content, user_avatar,image_link, created_at) values ($1,$2,$3,$4,$5,$6) RETURNING post_id", post.UserName, post.Title, post.Content, post.UserAvatar, post.ImageLink, post.DataTime).Scan(&post_id)
	if err != nil {
		return err
	}
	// fmt.Println(post_id)
	return nil
}

// osynan bastap jazamin buirsa
func (p *postRepo) Writecomments(comment domain.Comment) error {
	err := p.Db.QueryRow("insert into comments(user_name, user_avatar, post_id, content, created_at) values ($1,$2,$3,$4,$5)", comment.UserName, comment.UserAvatar, comment.PostID, comment.Content, time.Now()).Scan()
	if err != nil {
		return err
	}
	return nil
}

func (p *postRepo) WriteSession(character domain.Session) error {
	expiry := time.Now().Add(time.Hour * 24 * 7)
	err := p.Db.QueryRow("Insert into session(user_name,user_avatar,cookie_value,expiry_date) values ($1,$2,$3,$4)", character.UserName, character.UserAvatar, character.CookieValue, expiry).Scan()
	if err != nil {
		return err
	}

	return nil
}

func (p *postRepo) GetSession(CookieValue string) (domain.Session, error) {
	var session domain.Session

	data := p.Db.QueryRow("Select user_name,user_avatar, cookie_value,expiry_date from session where cookie_value = $1", CookieValue)

	err := data.Scan(&session.UserName, &session.UserAvatar, &session.CookieValue, &session.ExpiryDate)
	if err != nil {
		return domain.Session{}, err
	}

	return session, nil
}

func (p *postRepo) GetPostID(PostID string) (domain.Post, error) {
	var post domain.Post
	var Comments []domain.Comment
	id, err := strconv.Atoi(PostID)
	if err != nil {
		return domain.Post{}, fmt.Errorf("invalid post ID: %v", err)
	}
	data := p.Db.QueryRow("select post_id,user_name,content,user_avatar,image_link, created_at,title from posts where post_id = $1 ", id)

	err = data.Scan(&post.PostID, &post.UserName, &post.Content, &post.UserAvatar, &post.ImageLink, &post.DataTime, &post.Title)
	if err != nil {
		return domain.Post{}, err
	}
	comment, err := p.Db.Query("Select comment_id,user_name,user_avatar,post_id,content,created_at from comments where post_id = $1", id)
	if err != nil {
		return domain.Post{}, err
	}
	defer comment.Close()
	for comment.Next() {
		var tempComment domain.Comment

		err := comment.Scan(&tempComment.CommentID, &tempComment.UserName, &tempComment.UserAvatar, &tempComment.PostID, &tempComment.Content, &tempComment.DataTime)
		if err != nil {
			return domain.Post{}, err
		}
		Comments = append(Comments, tempComment)
	}
	post.Comments = Comments
	return post, nil
}

func (p *postRepo) UpdatePost() error {
	_, err := p.Db.Exec("Update posts set Archived = TRUE where created_at < NOW()- Interval  '1 minute' AND post_id NOT IN (select post_id from comments)")
	if err != nil {
		return err
	}
	_, err = p.Db.Exec("Update posts set Archived = TRUE where post_id IN (select post_id from comments Group by post_id having MAX(created_at) < NOW() - Interval '2 minutes')")

	return err
}

func (p *postRepo) ArchivedPosts() ([]domain.Post, error) {
	var posts []domain.Post
	data, err := p.Db.Query("select * from posts where archived = true")
	if err != nil {
		return nil, err
	}
	for data.Next() {
		var post domain.Post
		err := data.Scan(&post.PostID, &post.Title, &post.UserName, &post.Content, &post.UserAvatar, &post.ImageLink, &post.DataTime, &post.Archived)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}
