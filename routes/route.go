package routes

import (
	"articlesvc-kd7/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	articleHandler *handler.ArticleHandler,
) {
	// version api
	v1 := router.Group("/api/v1")

	// articles group endpoint
	articles := v1.Group("/articles")
	{
		articles.POST("", articleHandler.CreateArticle)
		articles.GET("", articleHandler.GetArticles)
	}
}
