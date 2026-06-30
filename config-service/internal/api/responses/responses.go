package responses

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
}

func OK(data interface{}) SuccessResponse {
	return SuccessResponse{Success: true, Data: data}
}

func Created(data interface{}) SuccessResponse {
	return SuccessResponse{Success: true, Data: data, Message: "created"}
}

func Deleted() SuccessResponse {
	return SuccessResponse{Success: true, Message: "deleted"}
}

func Err(err string) ErrorResponse {
	return ErrorResponse{Success: false, Error: err}
}
