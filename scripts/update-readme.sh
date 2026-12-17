#!/bin/sh
# Appends meaningful repository changes to the README learning log.
set -eu

ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"

README="$ROOT/README.md"
START_MARK='<!-- learning-log:start -->'
END_MARK='<!-- learning-log:end -->'
MODE=${1:-sync}

if [ ! -f "$README" ]; then
  echo "README.md is missing" >&2
  exit 1
fi

if ! grep -qF "$START_MARK" "$README" || ! grep -qF "$END_MARK" "$README"; then
  echo "README.md is missing the learning-log markers" >&2
  exit 1
fi

logged() {
  grep -qF "$1" "$README"
}

empty_patch() {
  [ -z "$1" ]
}

change_id() {
  printf '%s' "$1" | shasum | awk '{print $1}'
}

short_hash() {
  git rev-parse --short=7 "$1"
}

strip_subject() {
  text=$(printf '%s\n' "$1" | sed -E 's/^(feat|fix|docs|refactor|test|chore|style):[[:space:]]*//')
  first=$(printf '%s' "$text" | cut -c1 | tr '[:lower:]' '[:upper:]')
  rest=$(printf '%s' "$text" | cut -c2-)
  printf '%s%s\n' "$first" "$rest"
}

notes_for() {
  names="$1"
  patch="$2"
  notes_file=$(mktemp)

  add_note() {
    printf -- '- %s\n' "$1" >> "$notes_file"
  }

  has_name() {
    printf '%s\n' "$names" | grep -q "$1"
  }

  if has_name 'calculator.go'; then
    add_note "A calculator has to run in this process. The model sends an expression, the server evaluates it, and the text result goes back to the model."
  fi
  if has_name 'websearch.go'; then
    add_note "Hosted web search runs on xAI's side. The request only has to list the web_search tool."
  fi
  if has_name 'internal/services/tools/tools.go'; then
    add_note "Tool definitions and local tool execution live in internal/services/tools, so the chat service does not grow a branch for every tool."
  fi
  if printf '%s' "$patch" | grep -q 'PreviousResponseID'; then
    add_note "A local tool result goes back on the next request with previous_response_id, and that follow-up does not repeat the system prompt."
  fi
  if printf '%s' "$patch" | grep -q 'SystemPrompt\|Instructions:'; then
    add_note "The Responses API takes a system prompt on the instructions field, separate from the user message."
  fi
  if has_name 'internal/services/health/' || has_name 'internal/controllers/health/'; then
    add_note "GET /health reports that the process is up without calling the model."
  fi
  if has_name '^client/' || has_name 'client/'; then
    add_note "The React page keeps the thread on screen and sends only the latest message to POST /chat."
  fi
  if has_name 'wire.go' || has_name 'provider.go'; then
    add_note "Google Wire connects a controller to its service so main does not assemble that graph by hand."
  fi
  if has_name 'internal/domain/interfaces/'; then
    add_note "Controllers depend on interfaces, and the services implement those interfaces."
  fi
  if has_name 'router/router.go'; then
    add_note "Gin owns the routes: POST /chat, GET /health, and the built React page."
  fi
  if has_name 'pkg/env/'; then
    add_note "The API key is loaded from .env at startup instead of being hardcoded."
  fi
  if has_name 'contants/constant.go'; then
    add_note "Shared names, routes, and limits belong in the constants package."
  fi
  if has_name 'main.go' || has_name 'go.mod'; then
    add_note "The OpenAI Go SDK calls Grok when the base URL is the xAI API and the key is XAI_API_KEY."
  fi
  if has_name '.githooks/' || has_name 'scripts/update-readme.sh' || has_name 'scripts/install-git-hooks.sh'; then
    add_note "The pre-commit hook records the staged change in this log. The pre-push hook backfills a commit that skipped that step."
  fi
  if has_name 'AGENTS.md'; then
    add_note "AGENTS.md tells a future coding agent how this repo is laid out and how to leave the learning log intact."
  fi

  if [ ! -s "$notes_file" ]; then
    add_note "This change is part of the chatbot. The files above show where it landed."
  fi

  cat "$notes_file"
  rm -f "$notes_file"
}

heading_for() {
  names="$1"
  subject="$2"
  if [ -n "$subject" ]; then
    strip_subject "$subject"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'calculator.go'; then
    printf '%s\n' "Update the calculator"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'websearch.go'; then
    printf '%s\n' "Update web search"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'internal/services/health/'; then
    printf '%s\n' "Update the health check"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'client/'; then
    printf '%s\n' "Update the chat page"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'scripts/update-readme.sh\|.githooks/'; then
    printf '%s\n' "Keep the learning log up to date"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'pkg/env/'; then
    printf '%s\n' "Load configuration from the environment"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'contants/constant.go'; then
    printf '%s\n' "Update shared constants"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'internal/services/chat/'; then
    printf '%s\n' "Update reply generation"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'internal/services/tools/'; then
    printf '%s\n' "Update the tools"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'router/router.go'; then
    printf '%s\n' "Update the routes"
    return
  fi
  if printf '%s\n' "$names" | grep -q 'main.go'; then
    printf '%s\n' "Update how the server starts"
    return
  fi
  printf '%s\n' "Update the project"
}

append_entry() {
  entry_file="$1"
  tmp=$(mktemp)
  awk -v end="$END_MARK" -v entry_file="$entry_file" '
    $0 == end {
      while ((getline line < entry_file) > 0) {
        print line
      }
      close(entry_file)
      print ""
    }
    { print }
  ' "$README" > "$tmp"
  mv "$tmp" "$README"
}

next_number() {
  awk -v start="$START_MARK" -v end="$END_MARK" '
    $0 == start { inside = 1; next }
    $0 == end { inside = 0 }
    inside && /^[0-9]+\. / { count++ }
    END { print count + 0 }
  ' "$README"
}

write_entry() {
  marker_block="$1"
  heading="$2"
  names="$3"
  patch="$4"
  entry_file=$(mktemp)
  number=$(($(next_number) + 1))
  notes=$(notes_for "$names" "$patch" | sed 's/^/   /')
  {
    printf '%s\n' "$marker_block"
    printf '%s. **%s**\n' "$number" "$heading"
    printf '%s\n' "$notes"
  } > "$entry_file"
  append_entry "$entry_file"
  rm -f "$entry_file"
}

record_staged() {
  patch=$(git diff --cached -- . ':!README.md')
  names=$(git diff --cached --name-only -- . ':!README.md')
  if empty_patch "$patch"; then
    return 1
  fi
  id=$(change_id "$patch")
  marker="<!-- change:$id -->"
  if logged "$marker"; then
    return 1
  fi
  heading=$(heading_for "$names" "")
  write_entry "$marker" "$heading" "$names" "$patch"
  git add -- README.md
  return 0
}

record_commit() {
  commit="$1"
  short=$(short_hash "$commit")
  if logged "<!-- commit:$short -->"; then
    return 1
  fi
  patch=$(git show --format= "$commit" -- . ':!README.md')
  names=$(git diff-tree --no-commit-id --name-only -r "$commit" -- . ':!README.md')
  if empty_patch "$patch"; then
    return 1
  fi
  id=$(change_id "$patch")
  if logged "<!-- change:$id -->"; then
    return 1
  fi
  subject=$(git log -1 --format=%s "$commit")
  heading=$(heading_for "$names" "$subject")
  marker=$(printf '%s\n%s' "<!-- commit:$short -->" "<!-- change:$id -->")
  write_entry "$marker" "$heading" "$names" "$patch"
  return 0
}

commits_from_push() {
  if [ -t 0 ]; then
    if git rev-parse --abbrev-ref --symbolic-full-name '@{upstream}' >/dev/null 2>&1; then
      upstream=$(git rev-parse '@{upstream}')
      git rev-list --reverse "$upstream"..HEAD
    fi
    return
  fi
  while read -r local_ref local_sha remote_ref remote_sha; do
    [ -n "${local_sha:-}" ] || continue
    if [ "$local_sha" = "0000000000000000000000000000000000000000" ]; then
      continue
    fi
    if [ "$remote_sha" = "0000000000000000000000000000000000000000" ]; then
      git rev-list --reverse "$local_sha" --not --remotes
    else
      git rev-list --reverse "$remote_sha".."$local_sha"
    fi
  done
}

commit_readme() {
  git add -- README.md
  if git diff --cached --quiet -- README.md; then
    return 0
  fi
  if [ -n "$(git diff --cached --name-only | grep -v '^README.md$' || true)" ]; then
    echo "README.md has a new learning-log entry. Commit it before pushing." >&2
    exit 1
  fi
  git commit -m "docs: update the learning log" -- README.md >/dev/null
  echo "The learning log was committed. Push again to include it." >&2
  exit 1
}

case "$MODE" in
  pre-commit)
    record_staged || true
    ;;
  pre-push)
    changed=0
    commits=$(commits_from_push)
    for commit in $commits; do
      if record_commit "$commit"; then
        changed=1
      fi
    done
    if [ "$changed" -eq 1 ]; then
      commit_readme
    fi
    ;;
  sync)
    changed=0
    for commit in $(git rev-list --reverse HEAD); do
      if record_commit "$commit"; then
        changed=1
      fi
    done
    if [ "$changed" -eq 1 ]; then
      echo "README.md learning log updated"
    else
      echo "README.md learning log already covers the commits"
    fi
    ;;
  *)
    echo "usage: scripts/update-readme.sh pre-commit|pre-push|sync" >&2
    exit 1
    ;;
esac
