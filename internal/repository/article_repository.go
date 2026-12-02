package repository

import (
	"articlesvc-kd7/internal/errs"
	"articlesvc-kd7/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"

	"github.com/jmoiron/sqlx"
)

type ArticleRepository struct {
	db *sqlx.DB
}

// Article repository constructor
func NewArticleRepository(db *sqlx.DB) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}

func (r *ArticleRepository) CreateArticle(ctx context.Context, article *models.ArticleRequest) (*string, error) {
	var articleId string
	id := uuid.New()
	query := `
        INSERT INTO articles_kd7 (id, author_id, title, body)
        VALUES ($1, $2, $3, $4) RETURNING id
    `

	err := r.db.QueryRowxContext(
		ctx,
		query,
		id,
		article.AuthorId,
		article.Title,
		article.Body,
	).Scan(&articleId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrAuthorIdNotFound
		}
		return nil, err
	}

	return &articleId, nil
}

func (r *ArticleRepository) GetAllLatestArticles(ctx context.Context) ([]models.Article, error) {
	var articles []models.Article

	query := `
        SELECT ar.id, au.name AS author_name, ar.title, ar.body, ar.created_at FROM articles_kd7 ar JOIN authors au ON au.id = ar.author_id ORDER BY created_at DESC LIMIT 10;
    `

	err := r.db.SelectContext(ctx, &articles, query)
	if err != nil {
		return nil, err
	}

	return articles, nil
}

func (r *ArticleRepository) GetFilteredArticles(ctx context.Context, searchQuery string, author string) ([]models.Article, error) {
	var articles []models.Article
	args := []interface{}{}
	baseQuery := `
        SELECT ar.id, au.name AS author_name, ar.title, ar.body, ar.created_at
		FROM articles_kd7 ar JOIN authors au ON au.id = ar.author_id
		WHERE `
	fmt.Println("filter article called")

	if author != "" && searchQuery == "" {
		fmt.Println("using author")
		baseQuery += `
		au.name = $1`
		args = append(args, author)
	} else if author == "" && searchQuery != "" {
		fmt.Println("using query")
		baseQuery += `
		ar.search_vector @@ plainto_tsquery('simple', $1)`
		args = append(args, searchQuery)
	} else {
		fmt.Println("using both")
		baseQuery += `
		ar.search_vector @@ plainto_tsquery('simple', $1)
		AND au.name = $2`
		args = append(args, searchQuery)
		args = append(args, author)
	}

	baseQuery += `
		ORDER BY created_at DESC
		LIMIT 10;
	`

	fmt.Println(baseQuery)
	fmt.Println(args...)

	err := r.db.SelectContext(ctx, &articles, baseQuery, args...)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	fmt.Println(articles)

	return articles, nil
}
