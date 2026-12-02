package handler

import "articlesvc-kd7/internal/service"

type ArticleHandler struct {
	service *service.ArticleService
}

// Article handler constructor
func NewArticleHandler(service *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		service: service,
	}
}
