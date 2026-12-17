package constants

const (
	// XAIAPIKeyEnv is the environment variable that holds the xAI API key.
	XAIAPIKeyEnv = "XAI_API_KEY"
	// XAIBaseURL is the OpenAI-compatible inference endpoint.
	XAIBaseURL = "https://api.x.ai/v1"
	// GrokModel is the Grok model used for chat requests.
	GrokModel = "grok-4.3"
	// SystemPrompt is the instruction sent with every chat request.
	SystemPrompt = "You are Grok, a helpful assistant. Answer clearly and directly. Use the calculator tool for arithmetic."
	// FunctionCallType is the Responses output item that asks this server to run a function.
	FunctionCallType = "function_call"
	// CalculatorToolName is the function the model calls for arithmetic.
	CalculatorToolName = "calculator"
	// CalculatorToolDescription tells the model when to call the calculator.
	CalculatorToolDescription = "Evaluate one arithmetic expression. Use this for math. Supports numbers, +, -, *, /, parentheses, and decimals."
	// CalculatorExpressionParam is the argument that holds the expression.
	CalculatorExpressionParam = "expression"
	// CalculatorExpressionDescription describes the expression argument.
	CalculatorExpressionDescription = "Arithmetic expression to evaluate, such as (2+3)*4."
	// CalculatorInvalidExpressionMessage is returned to the model when the expression cannot be evaluated.
	CalculatorInvalidExpressionMessage = "invalid expression; use numbers, +, -, *, /, parentheses, and decimals"
	// CalculatorDivisionByZeroMessage is returned to the model when an expression divides by zero.
	CalculatorDivisionByZeroMessage = "division by zero"
	// CalculatorUnknownToolMessage is returned to the model when it calls a function this server does not run.
	UnknownToolMessage = "unknown tool"
	// CalculatorMissingCallIDMessage is returned when a function call has no call id.
	CalculatorMissingCallIDMessage = "function call is missing a call id"
	// MissingResponseIDMessage is returned when a tool follow-up has no previous response id.
	MissingResponseIDMessage = "model response is missing an id"
	// CalculatorToolRoundLimitMessage is returned when a reply needs more tool rounds than allowed.
	ToolRoundLimitMessage = "tool exceeded the allowed number of calls"
	// MaxToolRounds is how many model responses one reply may request while running tools.
	MaxToolRounds = 5
	// EnvFile is the dotenv file loaded at startup.
	EnvFile = ".env"
	// ServerAddress is the address the chat server listens on.
	ServerAddress = ":8080"
	// ChatRoute is the path the frontend calls.
	ChatRoute = "/chat"
	// HealthRoute is the path that reports whether the server is up.
	HealthRoute = "/health"
	// HealthStatus is the status value returned when the server is up.
	HealthStatus = "ok"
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
	// AllowMethodsValue lists the methods a browser may use.
	AllowMethodsValue = "GET, POST, OPTIONS"
	// AllowHeadersHeader is the CORS header that names the allowed request headers.
	AllowHeadersHeader = "Access-Control-Allow-Headers"
	// AllowHeadersValue allows the frontend to send a JSON content type.
	AllowHeadersValue = "Content-Type"
	// ClientIndexFile is the built React page served at the site root.
	ClientIndexFile = "./client/dist/index.html"
	// ClientAssetsRoute is the path Vite uses for built JS and CSS.
	ClientAssetsRoute = "/assets"
	// ClientAssetsDir is the built asset directory on disk.
	ClientAssetsDir = "./client/dist/assets"
)
