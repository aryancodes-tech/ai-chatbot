package tools

import (
	"errors"

	constants "01-basic-api-calling/contants"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

// Definitions returns the tools sent with every model request.
func Definitions() []responses.ToolUnionParam {
	return []responses.ToolUnionParam{
		webSearchTool(),
		calculatorTool(),
	}
}

// Outputs runs each function call in resp and returns the tool results to send back.
func Outputs(resp *responses.Response) (responses.ResponseInputParam, error) {
	var outputs responses.ResponseInputParam
	for _, item := range resp.Output {
		if item.Type != constants.FunctionCallType {
			continue
		}

		call := item.AsFunctionCall()
		if len(call.CallID) == 0 {
			return nil, errors.New(constants.CalculatorMissingCallIDMessage)
		}

		output := responses.ResponseInputItemParamOfFunctionCallOutput(run(call.Name, call.Arguments))
		output.OfFunctionCallOutput.CallID = openai.String(call.CallID)
		outputs = append(outputs, output)
	}

	return outputs, nil
}

// run executes one function call and returns the text to send back to the model.
func run(name string, arguments string) string {
	if name == constants.CalculatorToolName {
		return runCalculator(arguments)
	}

	return constants.UnknownToolMessage
}
