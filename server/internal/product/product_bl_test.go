package product_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	products "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/product"
)

func initUnitTests() products.ProductBL {
	mockDL := products.NewProductDLMock()
	return products.NewProductBL(mockDL)
}

func TestProductUnitGetProducts(t *testing.T) {
	ctx := context.Background()
	productBL := initUnitTests()

	t.Run("should get all grocery products", func(t *testing.T) {
		httpStatusCode, list, err := productBL.GetProducts(ctx)
		assert.Equal(t, http.StatusOK, httpStatusCode)
		require.NoError(t, err)
		require.Len(t, list, 5)
		assert.Equal(t, "Honeycrisp Apples", list[0].Name)
		assert.Equal(t, products.CategoryFruit, list[0].Category)
		assert.True(t, list[0].IsPerishable)
	})
}

func TestProductUnitGetProductsByID(t *testing.T) {
	ctx := context.Background()
	productBL := initUnitTests()

	t.Run("should get product by valid ID", func(t *testing.T) {
		httpStatusCode, item, err := productBL.GetProductsByID(ctx, "prod-1")
		assert.Equal(t, http.StatusOK, httpStatusCode)
		require.NoError(t, err)
		require.NotNil(t, item)
		assert.Equal(t, "Honeycrisp Apples", item.Name)
	})

	t.Run("should return bad request for empty ID", func(t *testing.T) {
		httpStatusCode, item, err := productBL.GetProductsByID(ctx, "   ")
		assert.Equal(t, http.StatusBadRequest, httpStatusCode)
		assert.Nil(t, item)
		assert.Error(t, err)
	})

	t.Run("should return not found for non-existent ID", func(t *testing.T) {
		httpStatusCode, item, err := productBL.GetProductsByID(ctx, "missing-id")
		assert.Equal(t, http.StatusNotFound, httpStatusCode)
		assert.Nil(t, item)
		assert.Error(t, err)
	})
}

func TestProductUnitInsertProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("success: insert valid grocery product and verify list size", func(t *testing.T) {
		productBL := initUnitTests()

		newProduct := &products.Product{
			Name:         "  Bananas  ",
			Price:        1.29,
			IsPerishable: true,
			Category:     products.CategoryFruit,
		}

		httpStatusCode, created, err := productBL.InsertProduct(ctx, newProduct)
		assert.Equal(t, http.StatusCreated, httpStatusCode)
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.NotEmpty(t, created.ID)
		assert.Equal(t, "Bananas", created.Name)
		assert.Equal(t, 1.29, created.Price)
		assert.True(t, created.IsPerishable)
		assert.Equal(t, products.CategoryFruit, created.Category)
		assert.False(t, created.CreatedAt.IsZero())
		assert.False(t, created.LastUpdatedAt.IsZero())
		assert.Equal(t, created.CreatedAt, created.LastUpdatedAt)
		assert.WithinDuration(t, time.Now().UTC(), created.CreatedAt, 5*time.Millisecond)
		assert.WithinDuration(t, time.Now().UTC(), created.LastUpdatedAt, 5*time.Millisecond)

		_, finalProducts, _ := productBL.GetProducts(ctx)
		assert.Len(t, finalProducts, 6)
	})

	t.Run("failure: reject empty name", func(t *testing.T) {
		productBL := initUnitTests()

		invalidProduct := &products.Product{
			Name:     "   ",
			Price:    1.99,
			Category: products.CategoryFruit,
		}

		httpStatusCode, created, err := productBL.InsertProduct(ctx, invalidProduct)
		assert.Equal(t, http.StatusBadRequest, httpStatusCode)
		assert.Error(t, err)
		assert.Nil(t, created)
	})

	t.Run("failure: reject negative price", func(t *testing.T) {
		productBL := initUnitTests()

		invalidProduct := &products.Product{
			Name:     "Milk",
			Price:    -2.50,
			Category: products.CategoryDairy,
		}

		httpStatusCode, created, err := productBL.InsertProduct(ctx, invalidProduct)
		assert.Equal(t, http.StatusBadRequest, httpStatusCode)
		assert.Error(t, err)
		assert.Nil(t, created)
	})

	t.Run("failure: reject invalid category", func(t *testing.T) {
		productBL := initUnitTests()

		invalidProduct := &products.Product{
			Name:     "Soda",
			Price:    2.00,
			Category: products.Category("BEVERAGE"),
		}

		httpStatusCode, created, err := productBL.InsertProduct(ctx, invalidProduct)
		assert.Equal(t, http.StatusBadRequest, httpStatusCode)
		assert.Error(t, err)
		assert.Nil(t, created)
	})
}

func TestProductUnitUpdateProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("success: updates product fields and preserves createdAt", func(t *testing.T) {
		productBL := initUnitTests()

		_, original, err := productBL.GetProductsByID(ctx, "prod-1")
		require.NoError(t, err)

		time.Sleep(2 * time.Millisecond)

		updatePayload := &products.Product{
			Name:         "Fuji Apples",
			Price:        3.49,
			IsPerishable: true,
			Category:     products.CategoryFruit,
		}

		status, updated, err := productBL.UpdateProduct(ctx, "prod-1", updatePayload)
		assert.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
		require.NotNil(t, updated)
		assert.Equal(t, "prod-1", updated.ID)
		assert.Equal(t, "Fuji Apples", updated.Name)
		assert.Equal(t, 3.49, updated.Price)
		assert.Equal(t, original.CreatedAt, updated.CreatedAt)
		assert.True(t, updated.LastUpdatedAt.After(original.LastUpdatedAt))
		assert.WithinDuration(t, time.Now().UTC(), updated.LastUpdatedAt, 5*time.Millisecond)
	})

	t.Run("failure: returns not found for unknown ID", func(t *testing.T) {
		productBL := initUnitTests()

		status, updated, err := productBL.UpdateProduct(ctx, "missing", &products.Product{
			Name:     "Milk",
			Price:    3.99,
			Category: products.CategoryDairy,
		})
		assert.Equal(t, http.StatusNotFound, status)
		assert.Nil(t, updated)
		assert.Error(t, err)
	})
}

func TestProductUnitDeleteProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("success: deletes existing product", func(t *testing.T) {
		productBL := initUnitTests()

		status, err := productBL.DeleteProduct(ctx, "prod-2")
		assert.Equal(t, http.StatusOK, status)
		require.NoError(t, err)

		_, remaining, _ := productBL.GetProducts(ctx)
		assert.Len(t, remaining, 4)
	})

	t.Run("failure: returns not found for unknown ID", func(t *testing.T) {
		productBL := initUnitTests()

		status, err := productBL.DeleteProduct(ctx, "missing")
		assert.Equal(t, http.StatusNotFound, status)
		assert.Error(t, err)
	})
}
