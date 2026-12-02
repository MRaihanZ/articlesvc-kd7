package service

import (
	"articlesvc-kd7/internal/models"
	"articlesvc-kd7/internal/repository"
	"context"
)

type ArticleService struct {
	repository *repository.ArticleRepository
}

// Article service constructor
func NewArticleService(repository *repository.ArticleRepository) *ArticleService {
	return &ArticleService{
		repository: repository,
	}
}

func (s *ArticleService) CreateArticle(ctx context.Context, article *models.ArticleRequest) (*string, error) {
	return s.repository.CreateArticle(ctx, article)
}

func (s *ArticleService) GetAllArticles(ctx context.Context, query string, author string) ([]models.Article, error) {
	if query == "" && author == "" {
		return s.repository.GetAllLatestArticles(ctx)
	} else {
		return s.repository.GetFilteredArticles(ctx, query, author)
	}
}
