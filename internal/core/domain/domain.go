package domain

import (
	"time"
)

type Post struct {
	UserName string
	DataTime time.Time
	PostId		int
	Title 	string
	Content  string

}

