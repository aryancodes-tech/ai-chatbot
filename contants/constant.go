package constants

const (
	// XAIAPIKeyEnv is the environment variable that holds the xAI API key.
	XAIAPIKeyEnv = "XAI_API_KEY"
	// XAIBaseURL is the OpenAI-compatible inference endpoint.
	XAIBaseURL = "https://api.x.ai/v1"
	// GrokModel is the Grok model used for chat requests.
	GrokModel = "grok-4.3"
	// EnvFile is the dotenv file loaded at startup.
	EnvFile = ".env"
	// ServerAddress is the address the chat server listens on.
	ServerAddress = ":8080"
	// ChatRoute is the path the frontend calls.
	ChatRoute = "/chat"
	// TextRequiredMessage is returned when the chat text field is empty.
	TextRequiredMessage = "text is required"
	// InvalidPayloadMessage is returned when the body is not valid JSON.
	InvalidPayloadMessage = "invalid JSON payload"
	// AllowOriginHeader is the CORS header that names the allowed frontend origin.
	AllowOriginHeader = "Access-Control-Allow-Origin"
	// AllowOriginValue allows any frontend origin to call the chat route.
	AllowOriginValue = "*"
	// AllowMethodsHeader is the CORS header that names the allowed methods.
	AllowMethodsHeader = "Access-Control-Allow-Methods"
	// AllowMethodsValue lists the methods a browser may use on the chat route.
	AllowMethodsValue = "POST, OPTIONS"
	// AllowHeadersHeader is the CORS header that names the allowed request headers.
	AllowHeadersHeader = "Access-Control-Allow-Headers"
	// AllowHeadersValue allows the frontend to send a JSON content type.
	AllowHeadersValue = "Content-Type"
)
