#!/bin/sh
# dev/adr.sh [base]                       Check that the ADRs that exist in base (default: where the branch left origin/main) keep their body. Only the status on line 3 may change. Requires git
set -eu
cd "$(dirname "$0")/.."
base=${1:-$(git merge-base origin/main HEAD)}
git rev-parse --verify --quiet "$base^{commit}" > /dev/null || { echo "$base: no such commit"; exit 1; }
status=0
for file in $(git diff --no-renames --diff-filter=D --name-only "$base" -- 'docs/adr/2*.md'); do
  echo "$file: an ADR cannot be removed or renamed. Mark it as replaced on line 3"
  status=1
done
for file in $(git diff --no-renames --diff-filter=M --name-only "$base" -- 'docs/adr/2*.md'); do
  if git diff -U0 "$base" -- "$file" | grep '^@@' | grep -qv '^@@ -3 +3 @@'; then
    echo "$file: the body of an ADR cannot change. Write a new ADR, and change only the status on line 3 of this one"
    status=1
  fi
done
exit $status
