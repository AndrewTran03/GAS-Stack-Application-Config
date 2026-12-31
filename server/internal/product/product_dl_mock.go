package product

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

var (
	seedTimestamp          = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	defaultGroceryProducts = []*Product{
		{
			ID:            "prod-1",
			Name:          "Honeycrisp Apples",
			Price:         2.99,
			IsPerishable:  true,
			CreatedAt:     seedTimestamp,
			LastUpdatedAt: seedTimestamp,
			Category:      CategoryFruit,
		},
		{
			ID:            "prod-2",
			Name:          "Organic Baby Spinach",
			Price:         3.49,
			IsPerishable:  true,
			CreatedAt:     seedTimestamp,
			LastUpdatedAt: seedTimestamp,
			Category:      CategoryVegetable,
		},
		{
			ID:            "prod-3",
			Name:          "Whole Wheat Sourdough",
			Price:         4.99,
			IsPerishable:  true,
			CreatedAt:     seedTimestamp,
			LastUpdatedAt: seedTimestamp,
			Category:      CategoryGrain,
		},
		{
			ID:            "prod-4",
			Name:          "Greek Plain Yogurt",
			Price:         5.49,
			IsPerishable:  true,
			CreatedAt:     seedTimestamp,
			LastUpdatedAt: seedTimestamp,
			Category:      CategoryDairy,
		},
		{
			ID:            "prod-5",
			Name:          "Extra Virgin Olive Oil",
			Price:         12.99,
			IsPerishable:  false,
			CreatedAt:     seedTimestamp,
			LastUpdatedAt: seedTimestamp,
			Category:      CategoryMisc,
		},
	}
)

type mockProductDL struct {
	mu       sync.RWMutex
	products []*Product
	nextSeq  int
}

func initProductsCopy(src []*Product) []*Product {
	productsCloned := make([]*Product, len(src))
	for i, item := range src {
		productCopy := *item
		productsCloned[i] = &productCopy
	}
	return productsCloned
}

func NewProductDLMock() ProductDL {
	productsCopy := initProductsCopy(defaultGroceryProducts)
	return &mockProductDL{
		products: productsCopy,
		nextSeq:  len(defaultGroceryProducts) + 1,
	}
}

func (r *mockProductDL) GetProducts(ctx context.Context) ([]*Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	log.Debug(ctx, "Fetched products from mock store", slog.Int("count", len(r.products)))
	return initProductsCopy(r.products), nil
}

func (r *mockProductDL) GetProductByID(ctx context.Context, productID string) (*Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, item := range r.products {
		if item.ID == productID {
			log.Debug(ctx, "Fetched product from mock store", slog.String("product_id", productID))
			productCopy := *item
			return &productCopy, nil
		}
	}
	log.Warn(ctx, "Product not found in mock store", slog.String("product_id", productID))
	return nil, fmt.Errorf("product with ID %s not found", productID)
}

func (r *mockProductDL) InsertProduct(ctx context.Context, productToInsert Product) (*Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if productToInsert.ID == "" {
		productToInsert.ID = fmt.Sprintf("prod-%d", r.nextSeq)
		r.nextSeq++
	} else {
		for _, existing := range r.products {
			if existing.ID == productToInsert.ID {
				log.Warn(ctx, "Duplicate product ID in mock store", slog.String("product_id", productToInsert.ID))
				return nil, fmt.Errorf("product with ID %s already exists", productToInsert.ID)
			}
		}
	}

	productCopy := productToInsert
	r.products = append(r.products, &productCopy)
	log.Debug(ctx, "Inserted product into mock store", slog.String("product_id", productCopy.ID))

	returned := productCopy
	return &returned, nil
}

func (r *mockProductDL) UpdateProduct(ctx context.Context, productToUpdate Product) (*Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, item := range r.products {
		if item.ID == productToUpdate.ID {
			productToUpdate.CreatedAt = item.CreatedAt
			productCopy := productToUpdate
			r.products[i] = &productCopy
			log.Debug(ctx, "Updated product in mock store", slog.String("product_id", productToUpdate.ID))

			returned := productCopy
			return &returned, nil
		}
	}
	log.Warn(ctx, "Product not found for update in mock store", slog.String("product_id", productToUpdate.ID))
	return nil, fmt.Errorf("product with ID %s not found", productToUpdate.ID)
}

func (r *mockProductDL) DeleteProduct(ctx context.Context, productID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, item := range r.products {
		if item.ID == productID {
			r.products = append(r.products[:i], r.products[i+1:]...)
			log.Debug(ctx, "Deleted product from mock store", slog.String("product_id", productID))
			return productID, nil
		}
	}
	log.Warn(ctx, "Product not found for delete in mock store", slog.String("product_id", productID))
	return "", fmt.Errorf("product with ID %s not found", productID)
}
