package seeder

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	TotalArticles = 1_000_000

	BatchSize = 5_000

	PrimaryAuthorArticles = 300_000

	RealArticleCount = 25

	RecentArticlesPerAuthor = 5
)

type Article struct {
	ID        string
	AuthorID  string
	Title     string
	Body      string
	CreatedAt time.Time
}

type ArticleDistribution struct {
	AuthorID string
	Total    int
	Real     int
	Mock     int
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// --------------------------------------------------
// Timestamp generation
// --------------------------------------------------

var (
	startDate = time.Date(
		2025, time.December, 2,
		0, 0, 0, 0,
		time.UTC,
	)

	endDate = time.Date(
		2026, time.December, 2,
		23, 59, 59, 0,
		time.UTC,
	)

	recentStart = time.Date(
		2026, time.November, 26,
		0, 0, 0, 0,
		time.UTC,
	)
)

func GenerateTimestamp(recent bool) time.Time {
	min := startDate
	max := endDate

	if recent {
		min = recentStart
	}

	duration := max.Sub(min)

	randomDuration := time.Duration(
		rng.Int63n(int64(duration)),
	)

	return min.Add(randomDuration)
}

// --------------------------------------------------
// Article distribution
// --------------------------------------------------

func GenerateDistribution(
	authors []Author,
) []ArticleDistribution {

	distributions := make(
		[]ArticleDistribution,
		len(authors),
	)

	// Author 1 receives exactly 300,000 articles.
	distributions[0] = ArticleDistribution{
		AuthorID: authors[0].ID,
		Total:    PrimaryAuthorArticles,
		Real:     len(RealArticles[0]),
		Mock:     PrimaryAuthorArticles - len(RealArticles[0]),
	}

	// Remaining 700,000 articles.
	remaining := TotalArticles - PrimaryAuthorArticles

	// Distribute randomly among authors 2–10.
	for i := 1; i < len(authors); i++ {

		authorsLeft := len(authors) - i - 1

		var allocation int

		if authorsLeft == 0 {
			allocation = remaining
		} else {

			minAllocation := remaining - (300_000 * authorsLeft)

			if minAllocation < 1 {
				minAllocation = 1
			}

			maxAllocation := remaining - authorsLeft

			if maxAllocation > 300_000 {
				maxAllocation = 300_000
			}

			allocation = minAllocation +
				rng.Intn(maxAllocation-minAllocation+1)
		}

		realCount := len(RealArticles[i])

		distributions[i] = ArticleDistribution{
			AuthorID: authors[i].ID,
			Total:    allocation,
			Real:     realCount,
			Mock:     allocation - realCount,
		}

		remaining -= allocation
	}

	return distributions
}

// --------------------------------------------------
// Mock article generation
// --------------------------------------------------

func GenerateMockTitle(sequence int) string {

	wordCount := 3 + rng.Intn(4)

	words := make([]string, wordCount)

	for i := 0; i < wordCount; i++ {
		word := gofakeit.Word()

		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}

	// Sequence guarantees unique titles.
	return fmt.Sprintf(
		"%s #%07d",
		strings.Join(words, " "),
		sequence,
	)
}

func GenerateMockBody() string {

	// Generate between 100 and 150 words.
	wordCount := 100 + rng.Intn(51)

	words := make([]string, wordCount)

	sentenceLength := 0

	for i := 0; i < wordCount; i++ {

		word := gofakeit.Word()

		if sentenceLength == 0 {
			word = strings.ToUpper(word[:1]) + word[1:]
		}

		words[i] = word

		sentenceLength++

		// End sentences approximately every 10–15 words.
		if sentenceLength >= 10+rng.Intn(6) ||
			i == wordCount-1 {

			words[i] += "."
			sentenceLength = 0
		}
	}

	return strings.Join(words, " ")
}

// --------------------------------------------------
// Article validation
// --------------------------------------------------

func ValidateRealArticles() error {
	expected := []int{
		5, 3, 3, 2, 2,
		2, 2, 2, 2, 2,
	}

	total := 0

	for authorIndex, expectedCount := range expected {
		articles, exists := RealArticles[authorIndex]

		if !exists {
			return fmt.Errorf(
				"missing article templates for author %d",
				authorIndex+1,
			)
		}

		if len(articles) != expectedCount {
			return fmt.Errorf(
				"author %d must have %d real articles, got %d",
				authorIndex+1,
				expectedCount,
				len(articles),
			)
		}

		for articleIndex, article := range articles {
			if strings.TrimSpace(article.Title) == "" {
				return fmt.Errorf(
					"author %d article %d has an empty title",
					authorIndex+1,
					articleIndex+1,
				)
			}

			if strings.TrimSpace(article.Body) == "" {
				return fmt.Errorf(
					"author %d article %d has an empty body",
					authorIndex+1,
					articleIndex+1,
				)
			}
		}

		total += len(articles)
	}

	if total != RealArticleCount {
		return fmt.Errorf(
			"expected %d real articles, got %d",
			RealArticleCount,
			total,
		)
	}

	return nil
}

// --------------------------------------------------
// Batch insertion
// --------------------------------------------------

func InsertArticleBatch(
	ctx context.Context,
	pool *pgxpool.Pool,
	batch [][]any,
) error {

	if len(batch) == 0 {
		return nil
	}

	_, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"articles_kd7"},
		[]string{
			"id",
			"author_id",
			"title",
			"body",
			"created_at",
		},
		pgx.CopyFromRows(batch),
	)

	if err != nil {
		return fmt.Errorf(
			"failed to insert article batch: %w",
			err,
		)
	}

	return nil
}

// --------------------------------------------------
// Main article seeder
// --------------------------------------------------

func SeedArticles(
	ctx context.Context,
	pool *pgxpool.Pool,
	distributions []ArticleDistribution,
) error {

	if err := ValidateRealArticles(); err != nil {
		return err
	}

	batch := make([][]any, 0, BatchSize)

	totalInserted := 0
	mockSequence := 0

	recentQuota := make(map[string]int)

	for _, distribution := range distributions {
		recentQuota[distribution.AuthorID] =
			RecentArticlesPerAuthor
	}

	// Helper for adding articles to batch.
	addArticle := func(article Article) error {

		batch = append(batch, []any{
			article.ID,
			article.AuthorID,
			article.Title,
			article.Body,
			article.CreatedAt,
		})

		if len(batch) >= BatchSize {

			if err := InsertArticleBatch(
				ctx,
				pool,
				batch,
			); err != nil {
				return err
			}

			totalInserted += len(batch)

			fmt.Printf(
				"Inserted %d / %d articles\n",
				totalInserted,
				TotalArticles,
			)

			batch = batch[:0]
		}

		return nil
	}

	// ----------------------------------------------
	// 1. Insert 25 real articles
	// ----------------------------------------------

	fmt.Println("Seeding real articles...")

	for authorIndex, articles := range RealArticles {

		authorID := distributions[authorIndex].AuthorID

		for _, template := range articles {

			article := Article{
				ID:        uuid.NewString(),
				AuthorID:  authorID,
				Title:     template.Title,
				Body:      template.Body,
				CreatedAt: GenerateTimestamp(false),
			}

			if err := addArticle(article); err != nil {
				return err
			}
		}
	}

	fmt.Println("Successfully generated real articles.")

	// ----------------------------------------------
	// 2. Generate mock articles
	// ----------------------------------------------

	fmt.Println("Generating mock articles...")

	for _, distribution := range distributions {

		fmt.Printf(
			"Generating articles for author: %s (%d articles)\n",
			distribution.AuthorID,
			distribution.Mock,
		)

		for i := 0; i < distribution.Mock; i++ {

			mockSequence++

			isRecent := false

			// Guarantee 5 recent articles per author.
			if recentQuota[distribution.AuthorID] > 0 {
				isRecent = true

				recentQuota[distribution.AuthorID]--
			}

			article := Article{
				ID:       uuid.NewString(),
				AuthorID: distribution.AuthorID,

				Title: GenerateMockTitle(mockSequence),

				Body: GenerateMockBody(),

				CreatedAt: GenerateTimestamp(isRecent),
			}

			if err := addArticle(article); err != nil {
				return err
			}
		}
	}

	// ----------------------------------------------
	// 3. Insert remaining records
	// ----------------------------------------------

	if len(batch) > 0 {

		if err := InsertArticleBatch(
			ctx,
			pool,
			batch,
		); err != nil {
			return err
		}

		totalInserted += len(batch)
	}

	if totalInserted != TotalArticles {
		return fmt.Errorf(
			"incorrect article count: expected %d, inserted %d",
			TotalArticles,
			totalInserted,
		)
	}

	fmt.Printf(
		"\nSuccessfully inserted %d articles!\n",
		totalInserted,
	)

	return nil
}
