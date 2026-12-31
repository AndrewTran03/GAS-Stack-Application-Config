package product

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/jmoiron/sqlx"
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
	products := []*Product{}
	query := `
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		ORDER BY created_at DESC
	`
	if err := p.db.SelectContext(ctx, &products, query); err != nil {
		return nil, err
	}
	return products, nil
}

func (p *productDL) GetProductByID(ctx context.Context, productID string) (*Product, error) {
	var found Product
	query := `
		SELECT id, name, price, is_perishable, created_at, last_updated_at, category
		FROM products
		WHERE id = ?
		LIMIT 1
	`
	if err := p.db.GetContext(ctx, &found, query, productID); err != nil {
		return nil, fmt.Errorf("product with ID %s not found: %w", productID, err)
	}
	return &found, nil
}

func (p *productDL) InsertProduct(ctx context.Context, productToInsert Product) (*Product, error) {
	if productToInsert.ID == "" {
		productToInsert.ID = generateProductID()
	}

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
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return nil, fmt.Errorf("product with ID %s not found", productToUpdate.ID)
	}

	return &productToUpdate, nil
}

func (p *productDL) DeleteProduct(ctx context.Context, productID string) (string, error) {
	res, err := p.db.ExecContext(ctx, "DELETE FROM products WHERE id = ? LIMIT 1", productID)
	if err != nil {
		return "", err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return "", fmt.Errorf("product with ID %s not found", productID)
	}

	return productID, nil
}
