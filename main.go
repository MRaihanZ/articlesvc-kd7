package main

import (
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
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

	// Initialize Gin.
	router := gin.Default()

	// Start application.
	log.Printf("%s is running on port %s", cfg.AppName, cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
