package repository

import "github.com/jmoiron/sqlx"

type ArticleRepository struct {
	db *sqlx.DB
}

// Article repository constructor
func NewArticleRepository(db *sqlx.DB) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}
