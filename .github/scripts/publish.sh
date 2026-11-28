#!/usr/bin/env bash
set -euo pipefail

module_dir=$1
tag_ref="refs/tags/$TAG"
branch_ref="refs/heads/$DEFAULT_BRANCH"

if git show-ref --verify --quiet "$tag_ref"; then
  if [[ "$(git show "$tag_ref:$MAJOR/GOWA-SOURCE.txt")" != "$(cat "$module_dir/GOWA-SOURCE.txt")" ]]; then
    echo "::error::$TAG already exists with different GOWA source"
    exit 1
  fi
  echo "$TAG already published from the same GOWA commit"
  exit 0
fi

latest=$(git for-each-ref --sort=-version:refname --format='%(refname:short)' "refs/tags/$MAJOR.*" |
  awk -v major="$MAJOR" '$0 ~ "^" major "\\.[0-9]+\\.[0-9]+$" && !found { print; found=1 }')

mkdir -p "$MAJOR"
rsync -a --delete --exclude='/.git' --exclude='/.github' "$module_dir/" "$MAJOR/"
git add -- "$MAJOR"
git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
  commit -m "Release Go SDK for GOWA $TAG"
git tag "$TAG"

if [[ -z "$latest" || "$(printf '%s\n' "$latest" "$TAG" | sort -V | tail -n 1)" == "$TAG" ]]; then
  git push --atomic origin "HEAD:$branch_ref" "$tag_ref"
else
  git push origin "$tag_ref"
fi
