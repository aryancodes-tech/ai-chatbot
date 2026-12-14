package responses

// HealthResponse is the JSON body returned by the health route.
type HealthResponse struct {
	// Status reports that the server is accepting requests.
	Status string `json:"status"`
}
