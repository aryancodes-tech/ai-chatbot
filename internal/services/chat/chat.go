package chat

import (
	"context"
	"errors"
	"log"

	constants "01-basic-api-calling/contants"
	"01-basic-api-calling/internal/services/tools"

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

// GenerateReply sends text to the model with the system prompt, web search, and the calculator, then returns the reply.
func (s *Service) GenerateReply(ctx context.Context, text string) (response string, err error) {
	log.Println("Request Log: ", text)

	params := responses.ResponseNewParams{
		Instructions: openai.String(constants.SystemPrompt),
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(text)},
		Model:        constants.GrokModel,
		Tools:        tools.Definitions(),
	}

	for round := 0; round < constants.MaxToolRounds; round++ {
		resp, respErr := s.client.Responses.New(ctx, params)
		if respErr != nil {
			err = respErr
			return
		}

		log.Println("Response Log: ", resp)

		outputs, opErr := tools.Outputs(resp)
		if opErr != nil {
			err = opErr
			return
		}

		if len(outputs) == 0 {
			response = resp.OutputText()
			return
		}

		if len(resp.ID) == 0 {
			err = errors.New(constants.MissingResponseIDMessage)
			return
		}

		// The previous response already carries the system prompt, so this follow-up only sends tool results.
		params = responses.ResponseNewParams{
			Input:              responses.ResponseNewParamsInputUnion{OfInputItemList: outputs},
			Model:              constants.GrokModel,
			Tools:              tools.Definitions(),
			PreviousResponseID: openai.String(resp.ID),
		}
	}

	err = errors.New(constants.ToolRoundLimitMessage)
	return
}
