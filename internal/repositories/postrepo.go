package repositories

import "database/sql"

type postRepo struct {
	Db *sql.DB
}

func NewDb(db *sql.DB) *postRepo {
	return &postRepo{Db: db}
}

func (R *postRepo) GetAllPost() (domain.Post, error) {

}
