package requests

// ChatRequest is the JSON body sent by the frontend.
type ChatRequest struct {
	// Text is the question to send to the model.
	Text string `json:"text"`
}
