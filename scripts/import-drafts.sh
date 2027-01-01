#!/usr/bin/env bash
# Adds drafts that aren't in the repo yet, checks them and opens a pull request.
# Used by the "Import drafts" workflow.
set -Eeuo pipefail
from=$1 course=$2 set=$3
added=0
while IFS= read -r -d '' file; do
  name=${file#"$from"/}
  [[ "$name" =~ ^unit-[0-9]+/[0-9.]+-[a-z0-9-]+\.md$ ]] || { echo "Skipping $name"; continue; }
  target=content/$course/$name
  # One subtopic, one file, even if its title has changed since.
  id=$(basename "$name" | sed 's/-.*//')
  if compgen -G "content/$course/*/$id-*.md" >/dev/null; then continue; fi
  mkdir -p "$(dirname "$target")"
  cp "$file" "$target"
  added=$((added + 1))
done < <(find "$from" -name '*.md' -print0 2>/dev/null | sort -z)

if [ "$added" = 0 ]; then
  echo "::notice::No new drafts in $course/$set."
  exit 0
fi
report=$(go run ./cmd/checkcontent -dir "content/$course" -outline "docs/$course-outline.md") || { echo "$report"; echo "::error::Some drafts failed the check."; exit 1; }
echo "$report"

branch=drafts-$course-$set-${GITHUB_RUN_ID:-local}
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git switch -c "$branch"
git add "content/$course"
git commit -qm "Import $added drafts for $course"
git push -u origin "$branch"
body="Adds $added drafts from S3 ($course/$set). They haven't been reviewed.

\`\`\`
$report
\`\`\`

See content/README.md for what to check."
gh pr create --head "$branch" --title "$added new drafts for $course" --body "$body" ||
  echo "::notice::GitHub didn't let the workflow open a pull request. Open it here: https://github.com/$GITHUB_REPOSITORY/compare/$branch?expand=1"
