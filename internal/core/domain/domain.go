package domain

import (
	"time"
)

type Post struct {
	UserName string
	DataTime time.Time
	PostId   string
	Title    string
	Content  string
}
