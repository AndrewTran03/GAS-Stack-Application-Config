package product_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	products "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/product"
)

func setupProductTestSQLite(t *testing.T) products.ProductDL {
	t.Helper()

	sqlxDB, err := sqlx.Open("sqlite", ":memory:")
	require.NoError(t, err)
	sqlxDB.SetMaxOpenConns(1)

	t.Cleanup(func() {
		_ = sqlxDB.Close()
	})

	_, err = sqlxDB.Exec(`
		CREATE TABLE products (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			is_perishable BOOLEAN NOT NULL DEFAULT TRUE,
			created_at DATETIME NOT NULL,
			last_updated_at DATETIME NOT NULL,
			category TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	return products.NewProductDL(sqlxDB)
}

func TestProductDLWithSQLiteTransactions(t *testing.T) {
	ctx := context.Background()

	t.Run("CRUD lifecycle commits and preserves created_at on update", func(t *testing.T) {
		dl := setupProductTestSQLite(t)

		createdAt := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
		inserted, err := dl.InsertProduct(ctx, products.Product{
			ID:            "prod-1",
			Name:          "Honeycrisp Apples",
			Price:         2.99,
			IsPerishable:  true,
			CreatedAt:     createdAt,
			LastUpdatedAt: createdAt,
			Category:      products.CategoryFruit,
		})
		require.NoError(t, err)
		require.Equal(t, "prod-1", inserted.ID)

		allProducts, err := dl.GetProducts(ctx)
		require.NoError(t, err)
		require.Len(t, allProducts, 1)
		require.Equal(t, "Honeycrisp Apples", allProducts[0].Name)

		updatedAt := createdAt.Add(time.Hour)
		updated, err := dl.UpdateProduct(ctx, products.Product{
			ID:            "prod-1",
			Name:          "Fuji Apples",
			Price:         3.49,
			IsPerishable:  true,
			CreatedAt:     updatedAt,
			LastUpdatedAt: updatedAt,
			Category:      products.CategoryFruit,
		})
		require.NoError(t, err)
		require.True(t, updated.CreatedAt.Equal(createdAt))
		require.Equal(t, "Fuji Apples", updated.Name)

		fetched, err := dl.GetProductByID(ctx, "prod-1")
		require.NoError(t, err)
		require.Equal(t, "Fuji Apples", fetched.Name)
		require.True(t, fetched.CreatedAt.Equal(createdAt))

		deletedID, err := dl.DeleteProduct(ctx, "prod-1")
		require.NoError(t, err)
		require.Equal(t, "prod-1", deletedID)

		remaining, err := dl.GetProducts(ctx)
		require.NoError(t, err)
		require.Empty(t, remaining)
	})

	t.Run("failed writes roll back cleanly without leaking open transactions", func(t *testing.T) {
		dl := setupProductTestSQLite(t)

		now := time.Now().UTC()
		_, err := dl.InsertProduct(ctx, products.Product{
			ID:            "prod-1",
			Name:          "Honeycrisp Apples",
			Price:         2.99,
			IsPerishable:  true,
			CreatedAt:     now,
			LastUpdatedAt: now,
			Category:      products.CategoryFruit,
		})
		require.NoError(t, err)

		// Duplicate primary key fails and rolls back cleanly.
		_, err = dl.InsertProduct(ctx, products.Product{
			ID:            "prod-1",
			Name:          "Duplicate Apples",
			Price:         3.99,
			IsPerishable:  true,
			CreatedAt:     now,
			LastUpdatedAt: now,
			Category:      products.CategoryFruit,
		})
		require.Error(t, err)

		// Missing lookup, update, and delete fail and roll back cleanly.
		_, err = dl.GetProductByID(ctx, "missing")
		require.Error(t, err)

		_, err = dl.UpdateProduct(ctx, products.Product{
			ID:       "missing",
			Name:     "Ghost Apple",
			Price:    1.99,
			Category: products.CategoryFruit,
		})
		require.Error(t, err)

		_, err = dl.DeleteProduct(ctx, "missing")
		require.Error(t, err)

		// Subsequent writes succeed on the same single-connection pool.
		_, err = dl.InsertProduct(ctx, products.Product{
			ID:            "prod-2",
			Name:          "Bananas",
			Price:         1.29,
			IsPerishable:  true,
			CreatedAt:     now,
			LastUpdatedAt: now,
			Category:      products.CategoryFruit,
		})
		require.NoError(t, err)

		allProducts, err := dl.GetProducts(ctx)
		require.NoError(t, err)
		require.Len(t, allProducts, 2)
	})
}
