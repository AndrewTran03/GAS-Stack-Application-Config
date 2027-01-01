package product_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes/routetest"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/product"
)

func TestProductProtocolGetAllProducts(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/products/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Response []product.Product `json:"response"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Response, 5)
	assert.Equal(t, "prod-1", body.Response[0].ID)
	assert.Equal(t, "Honeycrisp Apples", body.Response[0].Name)
	assert.Equal(t, product.CategoryFruit, body.Response[0].Category)
}

func TestProductProtocolGetProductByID(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/products/prod-1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Response product.Product `json:"response"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "prod-1", body.Response.ID)
	assert.Equal(t, "Honeycrisp Apples", body.Response.Name)
	assert.Equal(t, 2.99, body.Response.Price)
	assert.True(t, body.Response.IsPerishable)
	assert.Equal(t, product.CategoryFruit, body.Response.Category)
}

func TestProductProtocolGetProductByIDNotFound(t *testing.T) {
	assert.Nil(
		t,
		routetest.ProtocolAPITest[routetest.GET](
			t,
			"/api/v1/products/missing-id",
			http.StatusNotFound,
			nil,
			map[string]interface{}{
				"error": "product with ID missing-id not found",
			},
		),
	)
}

func TestProductProtocolInsertUpdateDeleteProduct(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)

	// 1. Insert new grocery product
	newProduct := map[string]interface{}{
		"name":         "Rolled Oats",
		"price":        4.25,
		"isPerishable": false,
		"category":     "GRAIN",
	}
	insertBytes, err := json.Marshal(newProduct)
	require.NoError(t, err)

	insertReq, _ := http.NewRequest(http.MethodPost, "/api/v1/products/", bytes.NewReader(insertBytes))
	insertReq.Header.Set("Content-Type", "application/json")
	insertW := httptest.NewRecorder()
	router.ServeHTTP(insertW, insertReq)

	assert.Equal(t, http.StatusCreated, insertW.Code)
	var insertBody struct {
		Response product.Product `json:"response"`
	}
	require.NoError(t, json.Unmarshal(insertW.Body.Bytes(), &insertBody))
	created := insertBody.Response
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "Rolled Oats", created.Name)
	assert.Equal(t, 4.25, created.Price)
	assert.False(t, created.IsPerishable)
	assert.Equal(t, product.CategoryGrain, created.Category)

	// 2. Update that product
	updatePayload := map[string]interface{}{
		"name":         "Steel Cut Oats",
		"price":        5.10,
		"isPerishable": false,
		"category":     "GRAIN",
	}
	updateBytes, err := json.Marshal(updatePayload)
	require.NoError(t, err)

	updateReq, _ := http.NewRequest(http.MethodPut, "/api/v1/products/"+created.ID, bytes.NewReader(updateBytes))
	updateReq.Header.Set("Content-Type", "application/json")
	updateW := httptest.NewRecorder()
	router.ServeHTTP(updateW, updateReq)

	assert.Equal(t, http.StatusOK, updateW.Code)
	var updateBody struct {
		Response product.Product `json:"response"`
	}
	require.NoError(t, json.Unmarshal(updateW.Body.Bytes(), &updateBody))
	assert.Equal(t, created.ID, updateBody.Response.ID)
	assert.Equal(t, "Steel Cut Oats", updateBody.Response.Name)
	assert.Equal(t, 5.10, updateBody.Response.Price)

	// 3. Delete that product
	deleteReq, _ := http.NewRequest(http.MethodDelete, "/api/v1/products/"+created.ID, nil)
	deleteW := httptest.NewRecorder()
	router.ServeHTTP(deleteW, deleteReq)

	assert.Equal(t, http.StatusOK, deleteW.Code)
	var deleteBody map[string]interface{}
	require.NoError(t, json.Unmarshal(deleteW.Body.Bytes(), &deleteBody))
	respVal, hasResponse := deleteBody["response"]
	assert.True(t, hasResponse)
	assert.Nil(t, respVal)
}

func TestProductProtocolInsertInvalidCategory(t *testing.T) {
	invalidProduct := map[string]interface{}{
		"name":         "Cola",
		"price":        1.99,
		"isPerishable": false,
		"category":     "DRINK",
	}
	assert.Nil(
		t,
		routetest.ProtocolAPITest[routetest.POST](
			t,
			"/api/v1/products/",
			http.StatusBadRequest,
			invalidProduct,
			map[string]interface{}{
				"error": "invalid product category (expected FRUIT, VEGETABLE, GRAIN, DAIRY, or MISC.)",
			},
		),
	)
}
