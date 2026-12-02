package handler

import (
	"articlesvc-kd7/internal/models"
	"articlesvc-kd7/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	service *service.ArticleService
}

// Article handler constructor
func NewArticleHandler(service *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		service: service,
	}
}

func (h *ArticleHandler) GetArticles(c *gin.Context) {
	searchQuery := c.Query("query")
	authorQuery := c.Query("author")

	var articles []models.Article
	var err error
	if searchQuery == "" || authorQuery == "" {
		articles, err = h.service.GetAllArticles(c.Request.Context())
	} else {
		articles, err = h.service.GetArticlesByQueryParams(c.Request.Context(), searchQuery, authorQuery)
	}

	if err != nil {
		msg := "Failed to retrieve articles"
		res := models.Response[error]{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  &msg,
			Data:   nil,
		}
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	if articles == nil {
		msg := "Article not found"
		res := models.Response[[]models.Article]{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  &msg,
			Data:   articles,
		}
		c.JSON(http.StatusNotFound, res)
		return
	}

	res := models.Response[[]models.Article]{
		Code:   http.StatusOK,
		Status: "ok",
		Error:  nil,
		Data:   articles,
	}
	c.JSON(http.StatusOK, res)
}
