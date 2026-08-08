package dto

type ErrorBody struct {
	Code    string `json:"code" example:"BAD_REQUEST"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}
