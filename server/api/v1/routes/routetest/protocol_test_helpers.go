package routetest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes"
)

type HTTPMethod interface {
	Value() string
}

type GET struct{}

func (GET) Value() string { return http.MethodGet }

type POST struct{}

func (POST) Value() string { return http.MethodPost }

type PUT struct{}

func (PUT) Value() string { return http.MethodPut }

type PATCH struct{}

func (PATCH) Value() string { return http.MethodPatch }

type DELETE struct{}

func (DELETE) Value() string { return http.MethodDelete }

// type OPTIONS struct{}
// func (OPTIONS) Value() string { return http.MethodOptions }

// type HEAD struct{}
// func (HEAD) Value() string { return http.MethodHead }

// type CONNECT struct{}
// func (CONNECT) Value() string { return http.MethodConnect }

// type TRACE struct{}
// func (TRACE) Value() string { return http.MethodTrace }

func setupProtocolAPITestRouter() *gin.Engine {
	// gin.SetMode(gin.TestMode)

	// router := gin.Default()
	// router.RedirectTrailingSlash = true

	return routes.SetupAndRegisterAPIRoutes()
}

func ProtocolAPITest[M HTTPMethod](t *testing.T, urlPath string, expectedStatusCode int, requestBody interface{}, expectedResponse interface{}) error {
	router := setupProtocolAPITestRouter()

	var bodyReader *bytes.Reader
	if requestBody != nil {
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(bodyBytes)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	method := *new(M) // create zero value of M
	req, _ := http.NewRequest(method.Value(), urlPath, bodyReader)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if expectedStatusCode != w.Code {
		return fmt.Errorf("expected status code does not match actual status code - EXPECTED: %d vs. ACTUAL: %d", expectedStatusCode, w.Code)
	}

	bodyAsBytes := w.Body.Bytes()
	var body map[string]interface{}
	if len(bodyAsBytes) > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			return err
		}
	}

	if expectedResponse != nil && len(bodyAsBytes) == 0 {
		return errors.New("expected response body should NOT be empty")
	} else if expectedResponse == nil && len(bodyAsBytes) > 0 {
		t.Logf("Unexpected non-empty body returned - Body: %v\n", body)
		t.Logf("Resp. Body Response: %v (type: %T)\n", body["response"], body["response"])
		t.Logf("Resp. Body Error: %v (type: %T)\n", body["error"], body["error"])
		return errors.New("expected response body should be empty but is not")
	}

	// Marshal expectedResponse to JSON and back so its Go types (e.g. int, struct)
	// match body's JSON-decoded types (e.g. float64, map) before comparing.
	if expectedResponse != nil {
		expectedBytes, err := json.Marshal(expectedResponse)
		if err != nil {
			return err
		}
		var normalizedExpected map[string]interface{}
		if err := json.Unmarshal(expectedBytes, &normalizedExpected); err != nil {
			return err
		}

		if !reflect.DeepEqual(normalizedExpected, body) {
			return fmt.Errorf("response body does not match expected response - EXPECTED: %v vs. ACTUAL: %v", normalizedExpected, body)
		}
	}
	return nil
}
