package domain

import (
	"time"
)

type Post struct {
	UserName   string
	DataTime   time.Time
	PostID     int
	Title      string
	Content    string
	UserAvatar string
	ImageLink  string
	Archived   bool
	Comments   []Comment
}

type Comment struct {
	CommentID  int
	ParentID   *int
	UserName   string
	UserAvatar string
	PostID     int
	Content    string
	Replies    []*Comment
	DataTime   time.Time
	ImageLink  string
}

type Session struct {
	UserName    string
	UserAvatar  string
	CookieValue string
	ExpiryDate  time.Time
}

type RickyMorty struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"image"`
}

type Response struct {
	Results []RickyMorty `json:"results"`
}

type Minio struct {
	Port              string
	MinioEndpoint     string
	BucketName        string
	MinioRootUser     string
	MinioRootPassword string
	MinioUseSSL       bool
}

type File struct {
	FileName  string
	Data      []byte
	ImageLink string
}

type Config struct {
	Port           string
	PostgresURL    string
	RedisAddr      string
	MinioURL       string
	MinioKey       string
	MinioSecret    string
	MinioBucket    string
	MinioPublicURL string
}
