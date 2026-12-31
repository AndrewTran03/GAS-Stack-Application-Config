package product

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type Category string

const (
	CategoryFruit     Category = "FRUIT"
	CategoryVegetable Category = "VEGETABLE"
	CategoryGrain     Category = "GRAIN"
	CategoryDairy     Category = "DAIRY"
	CategoryMisc      Category = "MISC."
)

func ValidCategories() []Category {
	return []Category{
		CategoryFruit,
		CategoryVegetable,
		CategoryGrain,
		CategoryDairy,
		CategoryMisc,
	}
}

func (c Category) IsValid() bool {
	switch c {
	case CategoryFruit, CategoryVegetable, CategoryGrain, CategoryDairy, CategoryMisc:
		return true
	default:
		return false
	}
}

type Product struct {
	ID            string    `json:"id"            db:"id"`
	Name          string    `json:"name"          db:"name"`
	Price         float64   `json:"price"         db:"price"`
	IsPerishable  bool      `json:"isPerishable"  db:"is_perishable"`
	CreatedAt     time.Time `json:"createdAt"     db:"created_at"`
	LastUpdatedAt time.Time `json:"lastUpdatedAt" db:"last_updated_at"`
	Category      Category  `json:"category"      db:"category"`
}

type ProductBL interface {
	GetProducts(ctx context.Context) (int, []*Product, error)
	GetProductsByID(ctx context.Context, productID string) (int, *Product, error)
	InsertProduct(ctx context.Context, productToInsert *Product) (int, *Product, error)
	UpdateProduct(ctx context.Context, productID string, productToUpdate *Product) (int, *Product, error)
	DeleteProduct(ctx context.Context, productID string) (int, error)
}

type productBL struct {
	dl ProductDL
}

type ProductDL interface {
	GetProducts(ctx context.Context) ([]*Product, error)
	GetProductByID(ctx context.Context, productID string) (*Product, error)
	InsertProduct(ctx context.Context, productToInsert Product) (*Product, error)
	UpdateProduct(ctx context.Context, productToUpdate Product) (*Product, error)
	DeleteProduct(ctx context.Context, productID string) (string, error)
}

type productDL struct {
	db *sqlx.DB
}
