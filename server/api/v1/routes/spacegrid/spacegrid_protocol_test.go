package spacegrid_test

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
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/spacegrid"
)

func TestSpaceGridProtocolGetAllRows(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/space-grid/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Response []spacegrid.SpaceRow `json:"response"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Response, 4)
	assert.Equal(t, "space-1", body.Response[0].ID)
	assert.Equal(t, "Starlink-15 (v1.0)", body.Response[0].Mission)
}

func TestSpaceGridProtocolGetRowByID(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/space-grid/space-1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Response spacegrid.SpaceRow `json:"response"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "space-1", body.Response.ID)
	assert.Equal(t, "SpaceX", body.Response.Company)
}

func TestSpaceGridProtocolGetRowByIDNotFound(t *testing.T) {
	assert.Nil(
		t,
		routetest.ProtocolAPITest[routetest.GET](
			t,
			"/api/v1/space-grid/missing-id",
			http.StatusNotFound,
			nil,
			map[string]interface{}{
				"error": "space row with ID missing-id not found",
			},
		),
	)
}

func TestSpaceGridProtocolInsertUpdateDeleteRow(t *testing.T) {
	router := routes.SetupAndRegisterAPIRoutesWithDB(nil)

	newRow := map[string]interface{}{
		"mission":    "Europa Clipper",
		"company":    "NASA",
		"location":   "Kennedy Space Center, FL, USA",
		"date":       "2024-10-14T00:00:00Z",
		"time":       "16:06:00 UTC",
		"rocket":     "Falcon Heavy",
		"price":      178000000,
		"successful": true,
	}
	insertBytes, err := json.Marshal(newRow)
	require.NoError(t, err)

	insertReq, _ := http.NewRequest(http.MethodPost, "/api/v1/space-grid/", bytes.NewReader(insertBytes))
	insertReq.Header.Set("Content-Type", "application/json")
	insertW := httptest.NewRecorder()
	router.ServeHTTP(insertW, insertReq)

	assert.Equal(t, http.StatusCreated, insertW.Code)
	var insertBody struct {
		Response spacegrid.SpaceRow `json:"response"`
	}
	require.NoError(t, json.Unmarshal(insertW.Body.Bytes(), &insertBody))
	created := insertBody.Response
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "Europa Clipper", created.Mission)

	updateRow := map[string]interface{}{
		"mission":    "Europa Clipper (Updated)",
		"company":    "NASA",
		"location":   "Kennedy Space Center, FL, USA",
		"date":       "2024-10-14T00:00:00Z",
		"time":       "16:06:00 UTC",
		"rocket":     "Falcon Heavy",
		"price":      180000000,
		"successful": true,
	}
	updateBytes, err := json.Marshal(updateRow)
	require.NoError(t, err)

	updateReq, _ := http.NewRequest(http.MethodPut, "/api/v1/space-grid/"+created.ID, bytes.NewReader(updateBytes))
	updateReq.Header.Set("Content-Type", "application/json")
	updateW := httptest.NewRecorder()
	router.ServeHTTP(updateW, updateReq)

	assert.Equal(t, http.StatusOK, updateW.Code)
	var updateBody struct {
		Response spacegrid.SpaceRow `json:"response"`
	}
	require.NoError(t, json.Unmarshal(updateW.Body.Bytes(), &updateBody))
	assert.Equal(t, "Europa Clipper (Updated)", updateBody.Response.Mission)

	deleteReq, _ := http.NewRequest(http.MethodDelete, "/api/v1/space-grid/"+created.ID, nil)
	deleteW := httptest.NewRecorder()
	router.ServeHTTP(deleteW, deleteReq)

	assert.Equal(t, http.StatusOK, deleteW.Code)
	var deleteBody map[string]interface{}
	require.NoError(t, json.Unmarshal(deleteW.Body.Bytes(), &deleteBody))
	respVal, hasResponse := deleteBody["response"]
	assert.True(t, hasResponse)
	assert.Nil(t, respVal)
}

func TestSpaceGridProtocolInsertInvalidPrice(t *testing.T) {
	invalidRow := map[string]interface{}{
		"mission":    "Test",
		"company":    "SpaceX",
		"location":   "FL",
		"date":       "2024-10-14T00:00:00Z",
		"time":       "12:00:00 UTC",
		"rocket":     "Falcon 9",
		"price":      -100,
		"successful": true,
	}
	assert.Nil(
		t,
		routetest.ProtocolAPITest[routetest.POST](
			t,
			"/api/v1/space-grid/",
			http.StatusBadRequest,
			invalidRow,
			map[string]interface{}{
				"error": "price cannot be negative",
			},
		),
	)
}
