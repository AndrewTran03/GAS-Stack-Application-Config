package product

import (
	"net/http"

	apiutils "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api"
	productbl "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/product"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/context"
)

type ProductHandler struct {
	bl productbl.ProductBL
}

func NewProductHandler(productBL productbl.ProductBL) *ProductHandler {
	return &ProductHandler{bl: productBL}
}

// GetProducts godoc
//
//	@Summary		Get all grocery products
//	@Description	Returns a list of all grocery store products
//	@Tags			Products
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	apiutils.APISuccessResponse{response=[]productbl.Product}	"Success response"
//	@Failure		500	{object}	apiutils.APIErrorResponse									"Internal server error"
//	@Router			/products [get]
func (handler *ProductHandler) GetProducts(c *context.APIContext) {
	httpStatusCode, res, err := handler.bl.GetProducts(c.Request.Context())
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// GetProductsByID godoc
//
//	@Summary		Get a grocery product by ID
//	@Description	Returns a grocery store product object by its ID
//	@Tags			Products
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string													true	"Product ID"
//	@Success		200	{object}	apiutils.APISuccessResponse{response=productbl.Product}	"Success response"
//	@Failure		400	{object}	apiutils.APIErrorResponse								"Invalid ID supplied"
//	@Failure		404	{object}	apiutils.APIErrorResponse								"Product not found"
//	@Router			/products/{id} [get]
func (handler *ProductHandler) GetProductsByID(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.GetProductsByID(c.Request.Context(), id)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// InsertProduct godoc
//
//	@Summary		Insert a new grocery product
//	@Description	Creates a new grocery store product and returns the created object
//	@Tags			Products
//	@Accept			json
//	@Produce		json
//	@Param			product	body		productbl.Product										true	"New Product"
//	@Success		201		{object}	apiutils.APISuccessResponse{response=productbl.Product}	"Product successfully created"
//	@Failure		400		{object}	apiutils.APIErrorResponse								"Invalid request body"
//	@Failure		500		{object}	apiutils.APIErrorResponse								"Internal server error"
//	@Router			/products [post]
func (handler *ProductHandler) InsertProduct(c *context.APIContext) {
	newProduct, err := context.RetrieveAndValidateJSONBodyPayload[productbl.Product](c)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.InsertProduct(c.Request.Context(), newProduct)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// UpdateProduct godoc
//
//	@Summary		Update an existing grocery product
//	@Description	Updates an existing grocery store product by ID and returns the updated object
//	@Tags			Products
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string													true	"Product ID"
//	@Param			product	body		productbl.Product										true	"Updated Product"
//	@Success		200		{object}	apiutils.APISuccessResponse{response=productbl.Product}	"Product successfully updated"
//	@Failure		400		{object}	apiutils.APIErrorResponse								"Invalid request"
//	@Failure		404		{object}	apiutils.APIErrorResponse								"Product not found"
//	@Router			/products/{id} [put]
func (handler *ProductHandler) UpdateProduct(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	updatedPayload, err := context.RetrieveAndValidateJSONBodyPayload[productbl.Product](c)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.UpdateProduct(c.Request.Context(), id, updatedPayload)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// DeleteProduct godoc
//
//	@Summary		Delete a grocery product
//	@Description	Deletes a grocery store product by ID
//	@Tags			Products
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string						true	"Product ID"
//	@Success		200	{object}	apiutils.APISuccessResponse	"Product deleted"
//	@Failure		400	{object}	apiutils.APIErrorResponse	"Invalid ID supplied"
//	@Failure		404	{object}	apiutils.APIErrorResponse	"Product not found"
//	@Router			/products/{id} [delete]
func (handler *ProductHandler) DeleteProduct(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, err := handler.bl.DeleteProduct(c.Request.Context(), id)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(nil))
}
