package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"

	"articlesvc-kd7/internal/handler"
	"articlesvc-kd7/internal/models"
	"articlesvc-kd7/internal/repository"
	"articlesvc-kd7/internal/service"
	"articlesvc-kd7/routes"
)

// Test application setup.
func setupTestApp(t *testing.T) (*gin.Engine, *sqlx.DB) {
	t.Helper()

	// load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	cfg := &models.Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSL_MODE"),
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	// Connect to test database.
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Close database after test completion.
	t.Cleanup(func() {
		db.Close()
	})

	// Initialize repositories.
	articleRepository := repository.NewArticleRepository(db)

	// Initialize services.
	articleService := service.NewArticleService(articleRepository)

	// Initialize handlers.
	articleHandler := handler.NewArticleHandler(articleService)

	// Initialize Gin.
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(gin.Recovery())

	// Register routes.
	routes.RegisterRoutes(
		router,
		articleHandler,
	)

	return router, db
}

// --------------------------------------------------
// POST /articles
// --------------------------------------------------

func TestCreateArticleEndpoint(t *testing.T) {
	router, db := setupTestApp(t)

	// Prepare request payload.
	payload := map[string]string{
		"author_id": "c49c92a2-ad46-401e-97cc-0b7a8c3d738a",
		"title":     "Integration Test Article",
		"body":      "This is an integration test article.",
	}

	requestBody, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to encode request body: %v", err)
	}

	// Create HTTP request.
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/articles",
		bytes.NewBuffer(requestBody),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	// Execute request.
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"Expected status %d, got %d. Response: %s",
			http.StatusCreated,
			response.Code,
			response.Body.String(),
		)
	}

	// Verify response.
	var result struct {
		Status string  `json:"status"`
		Error  *string `json:"error"`
		Data   *string `json:"data"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if result.Status != "ok" &&
		result.Error != nil {
		t.Errorf(
			"Unexpected response message: %s",
			*result.Error,
		)
	}

	// Verify database insertion.
	var count int

	err = db.Get(
		&count,
		`SELECT COUNT(*)
		FROM articles_kd7 ar 
		JOIN authors au ON au.id = ar.author_id
		WHERE ar.search_vector @@ plainto_tsquery('simple', $1)
		AND ar.author_id = $2`,
		payload["title"],
		payload["author_id"],
	)

	if err != nil {
		t.Fatalf("Failed to verify article insertion: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 inserted article, got %d", count)
	}

	// Cleanup test article.
	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM articles_kd7 WHERE id = $1`,
			*result.Data,
		)

		if err != nil {
			t.Errorf("Failed to cleanup test article: %v", err)
		}
	})
}

// --------------------------------------------------
// POST /articles - Invalid JSON
// --------------------------------------------------

func TestCreateArticleInvalidJSON(t *testing.T) {
	router, _ := setupTestApp(t)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/articles",
		bytes.NewBufferString(`test invalid json`),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Errorf(
			"Expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

// --------------------------------------------------
// POST /articles - Empty Fields
// --------------------------------------------------

func TestCreateArticleEmptyFields(t *testing.T) {
	router, _ := setupTestApp(t)

	payload := map[string]string{
		"author_id": "",
		"title":     "",
		"body":      "",
	}

	requestBody, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to encode request body: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/articles",
		bytes.NewBuffer(requestBody),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Errorf(
			"Expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

// --------------------------------------------------
// GET /articles
// --------------------------------------------------

func TestGetAllArticlesEndpoint(t *testing.T) {
	router, db := setupTestApp(t)

	// Create test article.
	author_id := "c49c92a2-ad46-401e-97cc-0b7a8c3d738a"
	id := uuid.New()
	title := "integration_test_title_" + time.Now().Format("150405.000000000")
	body := "integration_test_body_" + time.Now().Format("150405.000000000")

	var articleId string

	err := db.QueryRow(
		`INSERT INTO articles_kd7 (id, author_id, title, body)
        VALUES ($1, $2, $3, $4) RETURNING id`,
		id,
		author_id,
		title,
		body,
	).Scan(&articleId)

	if err != nil {
		t.Fatalf("Failed to create test article: %v", err)
	}

	// test request
	request := httptest.NewRequest(http.MethodGet, "/api/v1/articles", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"Expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var result struct {
		Data []struct {
			AuthorName string `json:"author_name"`
			ID         string `json:"id"`
			Title      string `json:"title"`
			Body       string `json:"body"`
		} `json:"data"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check whether the inserted user exists in response.
	found := false

	for _, article := range result.Data {
		if article.ID == articleId {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Test article was not found in response")
	}

	// Cleanup test article.
	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM articles_kd7 WHERE id = $1`,
			articleId,
		)

		if err != nil {
			t.Errorf("Failed to cleanup test article: %v", err)
		}
	})
}

// --------------------------------------------------
// GET /articles - All Filter
// --------------------------------------------------

func TestGetAllArticlesFilteredEndpoint(t *testing.T) {
	router, db := setupTestApp(t)

	// Create test article.
	author_id := "c49c92a2-ad46-401e-97cc-0b7a8c3d738a"
	id := uuid.New()
	title := "integration_test_title_" + time.Now().Format("150405.000000000")
	body := "integration_test_body_" + time.Now().Format("150405.000000000")

	var articleId string

	err := db.QueryRow(
		`INSERT INTO articles_kd7 (id, author_id, title, body)
        VALUES ($1, $2, $3, $4) RETURNING id`,
		id,
		author_id,
		title,
		body,
	).Scan(&articleId)

	if err != nil {
		t.Fatalf("Failed to create test article: %v", err)
	}

	// test request
	request := httptest.NewRequest(http.MethodGet, "/api/v1/articles?query=test%20title&author=Ricardo%20Peters", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"Expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var result struct {
		Data []struct {
			AuthorName string `json:"author_name"`
			ID         string `json:"id"`
			Title      string `json:"title"`
			Body       string `json:"body"`
		} `json:"data"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check whether the inserted user exists in response.
	found := false

	for _, article := range result.Data {
		if article.ID == articleId &&
			article.AuthorName == "Ricardo Peters" &&
			article.Title == title {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Test article was not found in response")
	}

	// Cleanup test article.
	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM articles_kd7 WHERE id = $1`,
			articleId,
		)

		if err != nil {
			t.Errorf("Failed to cleanup test article: %v", err)
		}
	})
}

// --------------------------------------------------
// GET /articles - Author Filter
// --------------------------------------------------

func TestGetAllArticlesAuthorFilteredEndpoint(t *testing.T) {
	router, db := setupTestApp(t)

	// Create test article.
	author_id := "c49c92a2-ad46-401e-97cc-0b7a8c3d738a"
	id := uuid.New()
	title := "integration_test_title_" + time.Now().Format("150405.000000000")
	body := "integration_test_body_" + time.Now().Format("150405.000000000")

	var articleId string

	err := db.QueryRow(
		`INSERT INTO articles_kd7 (id, author_id, title, body)
        VALUES ($1, $2, $3, $4) RETURNING id`,
		id,
		author_id,
		title,
		body,
	).Scan(&articleId)

	if err != nil {
		t.Fatalf("Failed to create test article: %v", err)
	}

	// test request
	request := httptest.NewRequest(http.MethodGet, "/api/v1/articles?author=Ricardo%20Peters", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"Expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var result struct {
		Data []struct {
			AuthorName string `json:"author_name"`
			ID         string `json:"id"`
			Title      string `json:"title"`
			Body       string `json:"body"`
		} `json:"data"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check whether the inserted user exists in response.
	found := false

	for _, article := range result.Data {
		if article.ID == articleId &&
			article.AuthorName == "Ricardo Peters" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Test article was not found in response")
	}

	// Cleanup test article.
	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM articles_kd7 WHERE id = $1`,
			articleId,
		)

		if err != nil {
			t.Errorf("Failed to cleanup test article: %v", err)
		}
	})
}

// --------------------------------------------------
// GET /articles - Query Filter
// --------------------------------------------------

func TestGetAllArticlesQueryFilterEndpoint(t *testing.T) {
	router, db := setupTestApp(t)

	// Create test article.
	author_id := "c49c92a2-ad46-401e-97cc-0b7a8c3d738a"
	id := uuid.New()
	title := "integration_test_title_" + time.Now().Format("150405.000000000")
	body := "integration_test_body_" + time.Now().Format("150405.000000000")

	var articleId string

	err := db.QueryRow(
		`INSERT INTO articles_kd7 (id, author_id, title, body)
        VALUES ($1, $2, $3, $4) RETURNING id`,
		id,
		author_id,
		title,
		body,
	).Scan(&articleId)

	if err != nil {
		t.Fatalf("Failed to create test article: %v", err)
	}

	// test request
	request := httptest.NewRequest(http.MethodGet, "/api/v1/articles?query=test%20title", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"Expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var result struct {
		Data []struct {
			AuthorName string `json:"author_name"`
			ID         string `json:"id"`
			Title      string `json:"title"`
			Body       string `json:"body"`
		} `json:"data"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check whether the inserted user exists in response.
	found := false

	for _, article := range result.Data {
		if article.ID == articleId &&
			article.AuthorName == "Ricardo Peters" &&
			article.Title == title {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Test article was not found in response")
	}

	// Cleanup test article.
	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM articles_kd7 WHERE id = $1`,
			articleId,
		)

		if err != nil {
			t.Errorf("Failed to cleanup test article: %v", err)
		}
	})
}
