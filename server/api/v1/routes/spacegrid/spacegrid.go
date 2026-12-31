package spacegrid

import (
	"net/http"

	apiutils "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/context"
	spacegridbl "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/spacegrid"
)

type SpaceGridHandler struct {
	bl spacegridbl.SpaceGridBL
}

func NewSpaceGridHandler(bl spacegridbl.SpaceGridBL) *SpaceGridHandler {
	return &SpaceGridHandler{bl: bl}
}

// GetSpaceRows godoc
//
//	@Summary		Get all space grid rows
//	@Description	Returns a list of all space launch records
//	@Tags			SpaceGrid
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	apiutils.APISuccessResponse{response=[]spacegridbl.SpaceRow}	"Success response"
//	@Failure		500	{object}	apiutils.APIErrorResponse										"Internal server error"
//	@Router			/space-grid [get]
func (handler *SpaceGridHandler) GetSpaceRows(c *context.APIContext) {
	httpStatusCode, res, err := handler.bl.GetSpaceRows(c.Request.Context())
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// GetSpaceRowByID godoc
//
//	@Summary		Get a space grid row by ID
//	@Description	Returns a space launch record by its ID
//	@Tags			SpaceGrid
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string														true	"Space Row ID"
//	@Success		200	{object}	apiutils.APISuccessResponse{response=spacegridbl.SpaceRow}	"Success response"
//	@Failure		400	{object}	apiutils.APIErrorResponse									"Invalid ID supplied"
//	@Failure		404	{object}	apiutils.APIErrorResponse									"Space row not found"
//	@Router			/space-grid/{id} [get]
func (handler *SpaceGridHandler) GetSpaceRowByID(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.GetSpaceRowByID(c.Request.Context(), id)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// InsertSpaceRow godoc
//
//	@Summary		Insert a new space grid row
//	@Description	Creates a new space launch record and returns the created object
//	@Tags			SpaceGrid
//	@Accept			json
//	@Produce		json
//	@Param			spaceRow	body		spacegridbl.SpaceRow										true	"New Space Row"
//	@Success		201			{object}	apiutils.APISuccessResponse{response=spacegridbl.SpaceRow}	"Space row created"
//	@Failure		400			{object}	apiutils.APIErrorResponse									"Invalid request body"
//	@Failure		500			{object}	apiutils.APIErrorResponse									"Internal server error"
//	@Router			/space-grid [post]
func (handler *SpaceGridHandler) InsertSpaceRow(c *context.APIContext) {
	newRow, err := context.RetrieveAndValidateJSONBodyPayload[spacegridbl.SpaceRow](c)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.InsertSpaceRow(c.Request.Context(), newRow)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// UpdateSpaceRow godoc
//
//	@Summary		Update an existing space grid row
//	@Description	Updates an existing space launch record by ID and returns the updated object
//	@Tags			SpaceGrid
//	@Accept			json
//	@Produce		json
//	@Param			id			path		string														true	"Space Row ID"
//	@Param			spaceRow	body		spacegridbl.SpaceRow										true	"Updated Space Row"
//	@Success		200			{object}	apiutils.APISuccessResponse{response=spacegridbl.SpaceRow}	"Space row updated"
//	@Failure		400			{object}	apiutils.APIErrorResponse									"Invalid request"
//	@Failure		404			{object}	apiutils.APIErrorResponse									"Space row not found"
//	@Router			/space-grid/{id} [put]
func (handler *SpaceGridHandler) UpdateSpaceRow(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	updatedPayload, err := context.RetrieveAndValidateJSONBodyPayload[spacegridbl.SpaceRow](c)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, res, err := handler.bl.UpdateSpaceRow(c.Request.Context(), id, updatedPayload)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(res))
}

// DeleteSpaceRow godoc
//
//	@Summary		Delete a space grid row
//	@Description	Deletes a space launch record by ID
//	@Tags			SpaceGrid
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string						true	"Space Row ID"
//	@Success		200	{object}	apiutils.APISuccessResponse	"Space row deleted"
//	@Failure		400	{object}	apiutils.APIErrorResponse	"Invalid ID supplied"
//	@Failure		404	{object}	apiutils.APIErrorResponse	"Space row not found"
//	@Router			/space-grid/{id} [delete]
func (handler *SpaceGridHandler) DeleteSpaceRow(c *context.APIContext) {
	id, err := c.StringParam("id")
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}

	httpStatusCode, err := handler.bl.DeleteSpaceRow(c.Request.Context(), id)
	if err != nil {
		c.IndentedJSON(httpStatusCode, apiutils.APIReturnErrorMsg(err.Error()))
		return
	}
	c.IndentedJSON(httpStatusCode, apiutils.APIReturnSuccessMsg(nil))
}
