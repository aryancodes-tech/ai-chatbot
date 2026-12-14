package responses

type ChatResponse struct {
	Text string `json:"text"`
}

// ErrorResponse is the JSON body returned when a request fails.
type ErrorResponse struct {
	// Status is the HTTP status code.
	Status int `json:"status"`
	// Error is the failure message.
	Error string `json:"error"`
}
