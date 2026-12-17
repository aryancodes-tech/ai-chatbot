package tools

import "github.com/openai/openai-go/v3/responses"

// webSearchTool is the hosted tool that searches and browses the internet.
func webSearchTool() responses.ToolUnionParam {
	return responses.ToolParamOfWebSearch(responses.WebSearchToolTypeWebSearch)
}
