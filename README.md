# AI chatbot

A local Grok chat app. A Go server calls the xAI Responses API, and a React page posts one message at a time. The model gets a system prompt, hosted web search, and a calculator that runs in this process.

The key lives in `.env` as `XAI_API_KEY`. The server listens on `:8080`.

```sh
go run main.go
```

The page is served from `client/dist`. Rebuild it with `npm run build` inside `client/` after changing the UI.

## What is here

- `main.go` builds an OpenAI-compatible client pointed at `https://api.x.ai/v1`.
- `internal/controllers` is the HTTP layer. Google Wire connects each controller to its service.
- `internal/services/chat` sends the reply request and repeats it while the model asks for a local tool.
- `internal/services/tools` registers web search and the calculator, then runs calculator calls.
- `internal/services/health` answers `GET /health`.
- `client/` is the React thread. It shows the conversation and sends only the latest message.

## What I have learned

This is the running log of the project. Each entry is one meaningful step. After `sh scripts/install-git-hooks.sh`, the pre-commit hook appends the next entry and includes it in that commit. The pre-push hook appends any commit that skipped that step, commits the log, and stops the push so the next push includes it.

<!-- learning-log:start -->

<!-- commit:1b62e6d -->
1. **Basic OpenAI-compatible Grok client**
   - The OpenAI Go SDK can call Grok when the base URL is xAI's API and the key is `XAI_API_KEY`.

<!-- commit:8d4aca5 -->
2. **Structural changes**
   - The model name, base URL, and env file name belong in one constants package, loaded from `.env` at startup.

<!-- commit:cf32611 -->
3. **Add code depth for scaling**
   - A chat request can move through a Gin route, a controller, a service interface, and the Grok client.
   - Google Wire builds that object graph so `main` does not construct it by hand.

<!-- commit:79e27db -->
4. **Add a UI for the chatbot**
   - The browser only has to post the latest message. The page keeps the thread, and the Go server serves the built React files.

<!-- commit:02044a3 -->
5. **Add a health route**
   - `GET /health` shows the process is up without spending a model call.

<!-- commit:07b576a -->
<!-- change:85e13c88506a6e47fbb76f2be41fd4a8af3a4b5c -->
6. **Add a system prompt**
   - The Responses API takes standing instructions on the `instructions` field, separate from the user's text.

<!-- commit:0cf920f -->
<!-- change:bc18d89b1a39cfa903d8a1e787a8179609b1b529 -->
7. **Add tool calls**
   - Hosted web search runs on xAI's side. Listing it on the request is enough.
   - A calculator has to run here. The model asks for an expression, this process evaluates it, and `previous_response_id` sends the result back so the model can finish the reply.
   - Chat, health, and tools belong together under `internal/services`.

<!-- change:08ab9ec3073c137a6053ca71d52ae43133b537eb -->
8. **Keep the learning log up to date**
   - A local tool result goes back on the next request with previous_response_id, and that follow-up does not repeat the system prompt.
   - The Responses API takes a system prompt on the instructions field, separate from the user message.
   - The pre-commit hook records the staged change in this log. The pre-push hook backfills a commit that skipped that step.
   - AGENTS.md tells a future coding agent how this repo is laid out and how to leave the learning log intact.

<!-- learning-log:end -->
