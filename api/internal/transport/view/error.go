package view

type ErrorResponse struct {
	Message string `json:"message" example:"invalid query"`
}

func NewErrorResponse(err error) ErrorResponse {
	return ErrorResponse{
		Message: err.Error(),
	}
}
