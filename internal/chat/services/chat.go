package services

import (
	"context"
	"log"

	constants "01-basic-api-calling/contants"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

// Service calls the model for chat replies.
type Service struct {
	// client is the OpenAI-compatible xAI client.
	client openai.Client
}

// NewService returns a chat service that uses client.
func NewService(client openai.Client) (*Service, error) {
	return &Service{client: client}, nil
}

// GenerateReply sends text to the model with the system prompt and returns the reply.
func (s *Service) GenerateReply(ctx context.Context, text string) (string, error) {
	log.Println("Request Log: ", text)

	resp, err := s.client.Responses.New(ctx, responses.ResponseNewParams{
		Instructions: openai.String(constants.SystemPrompt),
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(text)},
		Model:        constants.GrokModel,
	})
	if err != nil {
		return "", err
	}

	log.Println("Response Log: ", resp)

	return resp.OutputText(), nil
}
