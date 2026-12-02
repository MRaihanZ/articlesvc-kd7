package seeder

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RunSeeder(
	ctx context.Context,
	pool *pgxpool.Pool,
) error {

	fmt.Println("================================")
	fmt.Println("       DATABASE SEEDER")
	fmt.Println("================================")

	// 1. Generate authors.
	authors := GenerateAuthors()

	// 2. Generate article distribution.
	distributions := GenerateDistribution(authors)

	// 3. Insert authors.
	fmt.Println("\nSeeding authors...")

	if err := SeedAuthors(ctx, pool, authors); err != nil {
		return err
	}

	// 4. Print distribution.
	fmt.Println("\nArticle distribution:")

	for i, distribution := range distributions {

		fmt.Printf(
			"Author %d (%s): Total=%d | Real=%d | Mock=%d\n",
			i+1,
			authors[i].Name,
			distribution.Total,
			distribution.Real,
			distribution.Mock,
		)
	}

	// 5. Insert articles.
	fmt.Println("\nStarting article seeding...")

	if err := SeedArticles(
		ctx,
		pool,
		distributions,
	); err != nil {
		return err
	}

	fmt.Println("\n================================")
	fmt.Println("       SEEDING COMPLETED")
	fmt.Println("================================")

	return nil
}
