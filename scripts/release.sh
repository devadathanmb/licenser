#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'USAGE'
Usage: scripts/release.sh <version>

Examples:
  scripts/release.sh v1.0.1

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

if [[ $# -ne 1 ]]; then
  usage
  exit 1
fi

version="$1"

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
