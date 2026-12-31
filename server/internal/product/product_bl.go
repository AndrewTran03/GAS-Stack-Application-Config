package product

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

func NewProductBL(productDL ProductDL) ProductBL {
	return &productBL{dl: productDL}
}

func validateProductFields(productToValidate *Product) error {
	if productToValidate == nil {
		return errors.New("product payload is required")
	}

	productToValidate.Name = strings.TrimSpace(productToValidate.Name)
	if len(productToValidate.Name) == 0 {
		return errors.New("product name cannot be empty")
	}

	if productToValidate.Price < 0 {
		return errors.New("product price cannot be negative")
	}

	if !productToValidate.Category.IsValid() {
		return errors.New("invalid product category (expected FRUIT, VEGETABLE, GRAIN, DAIRY, or MISC.)")
	}

	return nil
}

func (r *productBL) GetProducts(ctx context.Context) (int, []*Product, error) {
	products, err := r.dl.GetProducts(ctx)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	return http.StatusOK, products, nil
}

func (r *productBL) GetProductsByID(ctx context.Context, productID string) (int, *Product, error) {
	trimmedID := strings.TrimSpace(productID)
	if trimmedID == "" {
		return http.StatusBadRequest, nil, errors.New("product ID cannot be empty")
	}

	desiredProduct, err := r.dl.GetProductByID(ctx, trimmedID)
	if err != nil {
		return http.StatusNotFound, nil, err
	}
	return http.StatusOK, desiredProduct, nil
}

func (r *productBL) InsertProduct(ctx context.Context, productToInsert *Product) (int, *Product, error) {
	if err := validateProductFields(productToInsert); err != nil {
		return http.StatusBadRequest, nil, err
	}

	now := time.Now().UTC()
	productToInsert.ID = strings.TrimSpace(productToInsert.ID)
	if productToInsert.CreatedAt.IsZero() {
		productToInsert.CreatedAt = now
	}
	productToInsert.LastUpdatedAt = now

	createdProduct, err := r.dl.InsertProduct(ctx, *productToInsert)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	return http.StatusCreated, createdProduct, nil
}

func (r *productBL) UpdateProduct(
	ctx context.Context,
	productID string,
	productToUpdate *Product,
) (int, *Product, error) {
	trimmedID := strings.TrimSpace(productID)
	if trimmedID == "" {
		return http.StatusBadRequest, nil, errors.New("product ID cannot be empty")
	}

	if err := validateProductFields(productToUpdate); err != nil {
		return http.StatusBadRequest, nil, err
	}

	productToUpdate.ID = trimmedID
	productToUpdate.LastUpdatedAt = time.Now().UTC()

	updatedProduct, err := r.dl.UpdateProduct(ctx, *productToUpdate)
	if err != nil {
		return http.StatusNotFound, nil, err
	}
	return http.StatusOK, updatedProduct, nil
}

func (r *productBL) DeleteProduct(ctx context.Context, productID string) (int, error) {
	trimmedID := strings.TrimSpace(productID)
	if trimmedID == "" {
		return http.StatusBadRequest, errors.New("product ID cannot be empty")
	}

	_, err := r.dl.DeleteProduct(ctx, trimmedID)
	if err != nil {
		return http.StatusNotFound, err
	}
	return http.StatusOK, nil
}
