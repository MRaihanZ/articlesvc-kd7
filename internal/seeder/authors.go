package seeder

import (
	"context"
	"fmt"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Author struct {
	ID   string
	Name string
}

const TotalAuthors = 10

func GenerateAuthors() []Author {
	authors := make([]Author, TotalAuthors)

	usedNames := make(map[string]bool)

	for i := 0; i < TotalAuthors; i++ {
		var name string

		for {
			name = gofakeit.Name()

			if !usedNames[name] {
				usedNames[name] = true
				break
			}
		}

		authors[i] = Author{
			ID:   uuid.NewString(),
			Name: name,
		}
	}

	return authors
}

func SeedAuthors(
	ctx context.Context,
	pool *pgxpool.Pool,
	authors []Author,
) error {

	rows := make([][]any, 0, len(authors))

	for _, author := range authors {
		rows = append(rows, []any{
			author.ID,
			author.Name,
		})
	}

	count, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"authors"},
		[]string{"id", "name"},
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		return fmt.Errorf("failed to seed authors: %w", err)
	}

	fmt.Printf("Successfully inserted %d authors\n", count)

	return nil
}
