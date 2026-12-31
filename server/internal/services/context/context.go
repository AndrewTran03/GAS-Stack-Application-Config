package context

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type APIContext struct {
	*gin.Context
}

type CustomHandlerFunc func(c *APIContext)

func APIContextMiddleware(handler CustomHandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiContext := &APIContext{Context: c}
		handler(apiContext)
	}
}

func (c *APIContext) IntParam(key string) (int, error) {
	intStr := c.Param(key)
	if intStr == "" {
		return -1, errors.New(fmt.Sprintf("Path parameter specified '%s' is missing", key))
	}
	intVal, err := strconv.Atoi(intStr)
	if err != nil {
		return -1, errors.New(fmt.Sprintf("Path parameter specified '%s' is not numeric", key))
	}
	return intVal, nil
}

func (c *APIContext) BoolParam(key string) (bool, error) {
	boolStr := c.Param(key)
	if boolStr == "" {
		return false, errors.New(fmt.Sprintf("Path parameter specified '%s' is missing", key))
	}
	boolVal, err := strconv.ParseBool(boolStr)
	if err != nil {
		return false, errors.New(fmt.Sprintf("Path parameter specified '%s' is not boolean", key))
	}
	return boolVal, nil
}

func (c *APIContext) StringParam(key string) (string, error) {
	strVal := c.Param(key)
	if strVal == "" {
		return "", fmt.Errorf("path parameter '%s' is missing", key)
	}
	return strVal, nil
}

func (c *APIContext) IntQuery(key string) (int, error) {
	intStr := c.Query(key)
	if intStr == "" {
		return -1, errors.New(fmt.Sprintf("Query parameter specified '%s' is missing", key))
	}
	intVal, err := strconv.Atoi(intStr)
	if err != nil {
		return -1, errors.New(fmt.Sprintf("Query parameter specified '%s' is not numeric", key))
	}
	return intVal, nil
}

func (c *APIContext) BoolQuery(key string) (bool, error) {
	boolStr := c.Query(key)
	if boolStr == "" {
		return false, errors.New(fmt.Sprintf("Query parameter specified '%s' is missing", key))
	}
	boolVal, err := strconv.ParseBool(boolStr)
	if err != nil {
		return false, errors.New(fmt.Sprintf("Query parameter specified '%s' is not boolean", key))
	}
	return boolVal, nil
}

// func (c *APIContext) StringQuery(key string) string {
// 	return c.Query(key)
// }

func RetrieveAndValidateJSONBodyPayload[T any](c *APIContext) (*T, error) {
	var bodyPayload T
	if err := c.ShouldBindJSON(&bodyPayload); err != nil {
		return nil, err
	}
	return &bodyPayload, nil
}
