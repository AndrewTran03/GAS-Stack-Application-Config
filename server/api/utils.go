package utils

type APIResponse struct {
	Response interface{} `json:"response,omitempty"`
	Error    string      `json:"error,omitempty"`
}

type APISuccessResponse struct {
	Response interface{} `json:"response"`
}

type APIErrorResponse struct {
	Error string `json:"error"`
}

func APIReturnSuccessMsg(res interface{}) APISuccessResponse {
	return APISuccessResponse{
		Response: res,
	}
}

func APIReturnErrorMsg(errMsg string) APIErrorResponse {
	return APIErrorResponse{
		Error: errMsg,
	}
}
