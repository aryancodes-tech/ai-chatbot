# Agent notes

This is a local Grok chatbot. Read `README.md` before changing behavior. The learning log there is the history of what the project does and what was learned. Keep it accurate.

## Layout

- `main.go` loads `.env`, builds the xAI client, and starts Gin on `:8080`.
- `router/` registers `POST /chat`, `GET /health`, and the built React page.
- `internal/controllers/chat` and `internal/controllers/health` are the HTTP handlers. Wire builds them.
- `internal/domain/interfaces` is what those handlers depend on.
- `internal/services/chat` calls the Responses API and loops while the model requests a local tool.
- `internal/services/tools` owns tool definitions and local tool execution. Add a new tool here.
- `internal/services/health` is the health check.
- `client/` is the React UI. It sends only the latest message.
- `contants/` holds shared strings and limits. The directory name is spelled `contants`. Keep using that path.

## Conventions

- Put hardcoded strings and limits in `contants`. Add a short comment on each new constant.
- Comment exported functions, and comment struct fields.
- Check empty strings with `len(...) == 0`.
- Do not commit `.env` or API keys.
- Do not rename packages or folders unless the task is a move.

## Replies and tools

`GenerateReply` sends `constants.SystemPrompt` as `instructions`, the user text as `input`, and `tools.Definitions()` as the tool list. Web search is hosted. The calculator is a function tool: `tools.Outputs` runs the call, and the next request sends that result with `previous_response_id`.

## Learning log

`scripts/update-readme.sh` appends to the block between `<!-- learning-log:start -->` and `<!-- learning-log:end -->`.

- On commit, `.githooks/pre-commit` records the staged change and includes it in that commit.
- Before push, `.githooks/pre-push` records any commit that skipped the hook. If it has to write a new entry, it commits `README.md` and stops the push so the next push includes that commit.

The visible log is a numbered list. Do not add commit ids or dates to it. Leave the hidden `<!-- commit:... -->` and `<!-- change:... -->` markers in place so the hooks do not append the same step twice. A fresh clone needs `sh scripts/install-git-hooks.sh` once. That copies the hooks into `.git/hooks`.
