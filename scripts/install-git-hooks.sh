#!/bin/sh
# Copies the shared hooks into .git/hooks so commit and push update the README.
set -eu
root=$(git rev-parse --show-toplevel)
cd "$root"
for hook in pre-commit pre-push; do
  cp "$root/.githooks/$hook" "$root/.git/hooks/$hook"
  chmod +x "$root/.git/hooks/$hook" "$root/.githooks/$hook"
done
chmod +x "$root/scripts/update-readme.sh"
echo "Installed pre-commit and pre-push hooks"
