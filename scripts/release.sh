#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'USAGE'
Usage: scripts/release.sh <version> [--watch]

Examples:
  scripts/release.sh v1.0.1
  scripts/release.sh v1.1.0 --watch

Notes:
  - Must be run from a clean git working tree on branch 'main'.
  - Runs 'make test' and 'make lint' before tagging.
  - Creates and pushes an annotated git tag to trigger GitHub Release workflow.
USAGE
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
  usage
  exit 0
fi

if [[ $# -lt 1 || $# -gt 2 ]]; then
  usage
  exit 1
fi

version="$1"
watch="false"

if [[ $# -eq 2 ]]; then
  if [[ "$2" != "--watch" ]]; then
    echo "Error: unknown option '$2'"
    usage
    exit 1
  fi
  watch="true"
fi

if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.]+)?$ ]]; then
  echo "Error: version must look like vMAJOR.MINOR.PATCH (example: v1.2.3)"
  exit 1
fi

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "Error: run this script inside the git repository"
  exit 1
fi

branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "$branch" != "main" ]]; then
  echo "Error: release tags must be created from 'main' (current: '$branch')"
  exit 1
fi

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "Error: working tree is not clean. Commit or stash changes first."
  exit 1
fi

echo "Fetching latest tags from origin..."
git fetch --tags origin

if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
  echo "Error: local tag '$version' already exists"
  exit 1
fi

if git ls-remote --exit-code --tags origin "refs/tags/$version" >/dev/null 2>&1; then
  echo "Error: remote tag '$version' already exists on origin"
  exit 1
fi

echo "Running test suite..."
make test

echo "Running lint checks..."
make lint

echo "Creating annotated tag $version..."
git tag -a "$version" -m "$version"

echo "Pushing tag $version to origin..."
git push origin "$version"

echo "Release workflow triggered for $version"

if [[ "$watch" == "true" ]]; then
  if ! command -v gh >/dev/null 2>&1; then
    echo "Warning: gh CLI not found; cannot watch workflow"
    exit 0
  fi

  run_id="$({ gh run list --workflow Release --limit 30 --json databaseId,headBranch,event --jq ".[] | select(.headBranch == \"$version\" and .event == \"push\") | .databaseId" || true; } | head -n 1)"

  if [[ -z "$run_id" ]]; then
    echo "Warning: could not find Release workflow run for tag $version"
    exit 0
  fi

  echo "Watching Release workflow run $run_id..."
  gh run watch "$run_id" --exit-status
fi
