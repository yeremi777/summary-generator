package types

type GenerateRequest struct {
	Text     string `json:"text"`
	Filename string `json:"filename"`
	Format   string `json:"format"`
}

type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}
