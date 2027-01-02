package product

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

func generateProductID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("prod-%d", len(defaultGroceryProducts)+1)
	}
	return "prod-" + hex.EncodeToString(buf)
}

func NewProductDL(dbConn *sqlx.DB) ProductDL {
	return &productDL{db: dbConn}
}

func (p *productDL) GetProducts(ctx context.Context) ([]*Product, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin products query transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback products query transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Querying products from database")
	products := []*Product{}
	query := `
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		ORDER BY created_at DESC
	`
	if err = tx.SelectContext(ctx, &products, query); err != nil {
		log.Error(ctx, "Database query failed for products", slog.String("error", err.Error()))
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error(ctx, "Failed to commit products query transaction", slog.String("error", err.Error()))
		return nil, err
	}

	log.Debug(ctx, "Loaded products from database", slog.Int("count", len(products)))
	return products, nil
}

func (p *productDL) getProductByID(ctx context.Context, q sqlx.QueryerContext, productID string) (*Product, error) {
	log.Debug(ctx, "Querying product by ID from database", slog.String("product_id", productID))
	var found Product
	query := p.db.Rebind(`
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		WHERE id = ?
		LIMIT 1
	`)
	if err := sqlx.GetContext(ctx, q, &found, query, productID); err != nil {
		log.Warn(
			ctx,
			"Database product lookup failed",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("product with ID %s not found: %w", productID, err)
	}
	return &found, nil
}

func (p *productDL) GetProductByID(ctx context.Context, productID string) (*Product, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(
			ctx,
			"Failed to begin product lookup transaction",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(
				ctx,
				"Failed to rollback product lookup transaction",
				slog.String("product_id", productID),
				slog.String("error", rbErr.Error()),
			)
		}
	}()

	found, err := p.getProductByID(ctx, tx, productID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit product lookup transaction",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	return found, nil
}

func (p *productDL) InsertProduct(ctx context.Context, productToInsert Product) (*Product, error) {
	if productToInsert.ID == "" {
		productToInsert.ID = generateProductID()
	}

	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin product insert transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback product insert transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Inserting product into database", slog.String("product_id", productToInsert.ID))
	query := tx.Rebind(`
		INSERT INTO products (id, name, price, is_perishable, created_at, last_updated_at, category)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = tx.ExecContext(
		ctx,
		query,
		productToInsert.ID,
		productToInsert.Name,
		productToInsert.Price,
		productToInsert.IsPerishable,
		productToInsert.CreatedAt,
		productToInsert.LastUpdatedAt,
		productToInsert.Category,
	)
	if err != nil {
		log.Error(
			ctx,
			"Database insert failed for product",
			slog.String("product_id", productToInsert.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit product insert transaction",
			slog.String("product_id", productToInsert.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return &productToInsert, nil
}

func (p *productDL) UpdateProduct(ctx context.Context, productToUpdate Product) (*Product, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin product update transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback product update transaction", slog.String("error", rbErr.Error()))
		}
	}()

	existing, err := p.getProductByID(ctx, tx, productToUpdate.ID)
	if err != nil {
		return nil, err
	}

	productToUpdate.CreatedAt = existing.CreatedAt

	log.Debug(ctx, "Updating product in database", slog.String("product_id", productToUpdate.ID))
	query := tx.Rebind(`
		UPDATE products
		SET name = ?, price = ?, is_perishable = ?, last_updated_at = ?, category = ?
		WHERE id = ?
	`)
	res, err := tx.ExecContext(
		ctx,
		query,
		productToUpdate.Name,
		productToUpdate.Price,
		productToUpdate.IsPerishable,
		productToUpdate.LastUpdatedAt,
		productToUpdate.Category,
		productToUpdate.ID,
	)
	if err != nil {
		log.Error(
			ctx,
			"Database update failed for product",
			slog.String("product_id", productToUpdate.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	rowsAffected, rowsErr := res.RowsAffected()
	if rowsErr == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database update matched no product rows", slog.String("product_id", productToUpdate.ID))
		return nil, fmt.Errorf("product with ID %s not found", productToUpdate.ID)
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit product update transaction",
			slog.String("product_id", productToUpdate.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	return &productToUpdate, nil
}

func (p *productDL) DeleteProduct(ctx context.Context, productID string) (string, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin product delete transaction", slog.String("error", err.Error()))
		return "", err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback product delete transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Deleting product from database", slog.String("product_id", productID))
	query := tx.Rebind("DELETE FROM products WHERE id = ?")
	res, err := tx.ExecContext(ctx, query, productID)
	if err != nil {
		log.Error(
			ctx,
			"Database delete failed for product",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	rowsAffected, rowsErr := res.RowsAffected()
	if rowsErr == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database delete matched no product rows", slog.String("product_id", productID))
		return "", fmt.Errorf("product with ID %s not found", productID)
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit product delete transaction",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	return productID, nil
}
