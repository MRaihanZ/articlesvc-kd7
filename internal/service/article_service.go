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

func (s *ArticleService) GetAllArticles(ctx context.Context) ([]models.Article, error) {
	return s.repository.GetAllLatestArticles(ctx)
}

func (s *ArticleService) GetArticlesByQueryParams(ctx context.Context, query string, author string) ([]models.Article, error) {
	return s.repository.GetFilteredArticles(ctx)
}
