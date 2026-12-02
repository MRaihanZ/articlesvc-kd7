package models

type Article struct {
	AuthorName string `db:"author_name" json:"author_name"`
	ID         string `db:"id" json:"id"`
	Title      string `db:"title" json:"title"`
	Body       string `db:"body" json:"body"`
	CreatedAt  string `db:"created_at" json:"created_at"`
}

type ArticleRequest struct {
	AuthorId string `db:"author_id" json:"author_id" binding:"required"`
	Title    string `db:"title" json:"title" binding:"required"`
	Body     string `db:"body" json:"body" binding:"required"`
}
