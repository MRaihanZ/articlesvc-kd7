package main

import (
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
	"articlesvc-kd7/internal/handler"
	"articlesvc-kd7/internal/repository"
	"articlesvc-kd7/internal/service"
	"articlesvc-kd7/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration.
	cfg := config.LoadConfig()

	// Initialize database.
	db, err := database.ConnDB(cfg)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()

	// Set app mode
	gin.SetMode(cfg.AppMode)

	// Initialize repositories.
	articleRepository := repository.NewArticleRepository(db)

	// Initialize services.
	articleService := service.NewArticleService(articleRepository)

	// Initialize handlers.
	articleHandler := handler.NewArticleHandler(articleService)

	// Initialize Gin.
	router := gin.Default()

	// Register routes.
	routes.RegisterRoutes(router, articleHandler)

	// Start application.
	log.Printf("%s is running on port %s", cfg.AppName, cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
