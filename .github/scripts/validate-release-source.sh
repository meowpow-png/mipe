#!/usr/bin/env bash

set -euo pipefail

if [[ ! "$RELEASE_TAG" =~ ^runtime/v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "Release tag must match runtime/vMAJOR.MINOR.PATCH: $RELEASE_TAG" >&2
  exit 1
fi

release_version="${RELEASE_TAG#runtime/v}"
source_sha="$(git rev-parse "${RELEASE_TAG}^{commit}")"

if ! git fetch --no-tags origin "+refs/heads/main:refs/remotes/origin/main"; then
  echo "Branch main could not be fetched." >&2
  exit 1
fi

if ! git merge-base --is-ancestor "$source_sha" origin/main; then
  echo "Release tag $RELEASE_TAG must point to a commit reachable from main." >&2
  exit 1
fi

{
  echo "release_tag=$RELEASE_TAG"
  echo "release_version=$release_version"
  echo "image_tag=v$release_version"
  echo "source_sha=$source_sha"
} >> "$GITHUB_OUTPUT"
