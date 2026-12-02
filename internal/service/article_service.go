package service

import "articlesvc-kd7/internal/repository"

type ArticleService struct {
	repository *repository.ArticleRepository
}

// Article service constructor
func NewArticleService(repository *repository.ArticleRepository) *ArticleService {
	return &ArticleService{
		repository: repository,
	}
}
