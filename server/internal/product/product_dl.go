package product

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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
	log.Debug(ctx, "Querying products from MySQL")
	products := []*Product{}
	query := `
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		ORDER BY created_at DESC
	`
	if err := p.db.SelectContext(ctx, &products, query); err != nil {
		log.Error(ctx, "MySQL query failed for products", slog.String("error", err.Error()))
		return nil, err
	}
	log.Debug(ctx, "Loaded products from MySQL", slog.Int("count", len(products)))
	return products, nil
}

func (p *productDL) GetProductByID(ctx context.Context, productID string) (*Product, error) {
	log.Debug(ctx, "Querying product by ID from MySQL", slog.String("product_id", productID))
	var found Product
	query := `
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		WHERE id = ?
		LIMIT 1
	`
	if err := p.db.GetContext(ctx, &found, query, productID); err != nil {
		log.Warn(
			ctx,
			"MySQL product lookup failed",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("product with ID %s not found: %w", productID, err)
	}
	return &found, nil
}

func (p *productDL) InsertProduct(ctx context.Context, productToInsert Product) (*Product, error) {
	if productToInsert.ID == "" {
		productToInsert.ID = generateProductID()
	}

	log.Debug(ctx, "Inserting product into MySQL", slog.String("product_id", productToInsert.ID))
	query := `
		INSERT INTO products (id, name, price, is_perishable, created_at, last_updated_at, category)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := p.db.ExecContext(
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
			"MySQL insert failed for product",
			slog.String("product_id", productToInsert.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return &productToInsert, nil
}

func (p *productDL) UpdateProduct(ctx context.Context, productToUpdate Product) (*Product, error) {
	existing, err := p.GetProductByID(ctx, productToUpdate.ID)
	if err != nil {
		return nil, err
	}

	productToUpdate.CreatedAt = existing.CreatedAt

	log.Debug(ctx, "Updating product in MySQL", slog.String("product_id", productToUpdate.ID))
	query := `
		UPDATE products
		SET name = ?, price = ?, is_perishable = ?, last_updated_at = ?, category = ?
		WHERE id = ?
	`
	res, err := p.db.ExecContext(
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
			"MySQL update failed for product",
			slog.String("product_id", productToUpdate.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		log.Warn(ctx, "MySQL update matched no product rows", slog.String("product_id", productToUpdate.ID))
		return nil, fmt.Errorf("product with ID %s not found", productToUpdate.ID)
	}

	return &productToUpdate, nil
}

func (p *productDL) DeleteProduct(ctx context.Context, productID string) (string, error) {
	log.Debug(ctx, "Deleting product from MySQL", slog.String("product_id", productID))
	res, err := p.db.ExecContext(ctx, "DELETE FROM products WHERE id = ? LIMIT 1", productID)
	if err != nil {
		log.Error(
			ctx,
			"MySQL delete failed for product",
			slog.String("product_id", productID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		log.Warn(ctx, "MySQL delete matched no product rows", slog.String("product_id", productID))
		return "", fmt.Errorf("product with ID %s not found", productID)
	}

	return productID, nil
}
