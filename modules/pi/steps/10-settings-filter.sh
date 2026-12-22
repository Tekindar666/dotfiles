#!/usr/bin/env bash
set -euo pipefail

# Pi writes local state into settings.json; this git filter keeps those keys out of commits.
repo="$(cd "$MODULE_DIR/../.." && pwd)"
clean="jq --indent 2 'del(.lastChangelogVersion, .deviceId, .extensionChangelogVersions)'"

if [[ "$(git -C "$repo" config --get filter.pi-settings.clean || true)" == "$clean" ]]; then
    printf 'Pi settings git filter is configured\n'
    exit 0
fi

if [[ "$DRY_RUN" == 1 ]]; then
    printf 'would run: git -C %q config filter.pi-settings.clean %q\n' "$repo" "$clean"
    exit 0
fi

git -C "$repo" config filter.pi-settings.clean "$clean"
printf 'Configured the Pi settings git filter\n'
