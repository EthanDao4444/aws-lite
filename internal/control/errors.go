package control

type Details map[string]any

type APIError struct {
	Code      string  `json:"code"`
	Message   string  `json:"message"`
	RequestID string  `json:"requestId"`
	Retryable bool    `json:"retryable"`
	Details   Details `json:"details"`
}

type ErrorResponse struct {
	Err APIError `json:"error"`
}
