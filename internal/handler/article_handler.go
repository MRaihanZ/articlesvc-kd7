package handler

import (
	"articlesvc-kd7/internal/errs"
	"articlesvc-kd7/internal/models"
	"articlesvc-kd7/internal/service"
	"errors"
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

	articles, err := h.service.GetAllArticles(c.Request.Context(), searchQuery, authorQuery)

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

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var articleReq models.ArticleRequest

	// Bind and validate JSON request.
	if err := c.ShouldBindJSON(&articleReq); err != nil {
		msg := "Invalid request payload"
		res := models.Response[error]{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  &msg,
			Data:   nil,
		}
		c.JSON(http.StatusBadRequest, res)
		return
	}

	// Execute service.
	article, err := h.service.CreateArticle(c.Request.Context(), &articleReq)
	if err != nil {
		var code int
		var msg string
		switch {
		case errors.Is(err, errs.ErrAuthorIdNotFound):
			code = http.StatusBadRequest
			msg = err.Error()
		default:
			code = http.StatusInternalServerError
			msg = "Failed to create article"
		}
		res := models.Response[error]{
			Code:   code,
			Status: "error",
			Error:  &msg,
			Data:   nil,
		}
		c.JSON(code, res)
		return
	}

	res := models.Response[*string]{
		Code:   http.StatusCreated,
		Status: "ok",
		Error:  nil,
		Data:   article,
	}
	c.JSON(http.StatusCreated, res)
}
