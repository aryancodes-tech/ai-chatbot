package main

import (
	constants "01-basic-api-calling/contants"
	"01-basic-api-calling/pkg/env"
	"01-basic-api-calling/router"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	if err := env.LoadEnv(); err != nil {
		panic(err)
	}

	apiKey, err := env.LoadAPIKey()
	if err != nil {
		panic(err)
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(constants.XAIBaseURL),
	)

	r, err := router.New(client)
	if err != nil {
		panic(err)
	}

	if err := r.Run(constants.ServerAddress); err != nil {
		panic(err)
	}
}
