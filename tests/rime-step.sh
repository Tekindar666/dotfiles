#!/usr/bin/env bash
# Runs the rime step with a stub git, so the real rime-ice is never cloned.

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STEP="$REPO_DIR/modules/rime/steps/clone-rime-ice.sh"
URL="https://github.com/iDvel/rime-ice.git"
TEST_ROOT="$(mktemp -d)"
trap 'rm -rf "$TEST_ROOT"' EXIT
GIT_LOG="$TEST_ROOT/git.log"

mkdir -p "$TEST_ROOT/bin" "$TEST_ROOT/home"
cat >"$TEST_ROOT/bin/git" <<STUB
#!/usr/bin/env bash
printf '%s\n' "\$*" >>"$GIT_LOG"
[[ "\$*" == *"remote get-url origin" ]] && printf '%s\n' "$URL"
[[ "\${1:-}" == clone ]] && mkdir -p "\${!#}"
exit 0
STUB
chmod +x "$TEST_ROOT/bin/git"

fail() {
    echo "$1" >&2
    exit 1
}

run_step() {
    : >"$GIT_LOG"
    HOME="$TEST_ROOT/home" PLATFORM=arch DRY_RUN="$1" RIME_DIR="$2" PATH="$TEST_ROOT/bin:$PATH" \
        bash "$STEP" 2>&1
}

expect_no_clone() {
    ! grep -q '^clone' "$GIT_LOG" || fail "Unexpected clone: $1"
}

missing="$TEST_ROOT/missing/rime"
run_step 0 "$missing" >/dev/null
grep -qx "clone --depth 1 $URL $missing" "$GIT_LOG" || fail "Missing dir was not cloned"

empty="$TEST_ROOT/empty"
mkdir "$empty"
run_step 0 "$empty" >/dev/null
grep -qx "clone --depth 1 $URL $empty" "$GIT_LOG" || fail "Empty dir was not cloned"

full="$TEST_ROOT/full"
mkdir "$full"
touch "$full/default.userdb"
output="$(run_step 0 "$full")" || fail "Non-empty dir did not exit 0"
grep -q '^warning:' <<<"$output" || fail "Non-empty dir did not warn: $output"
expect_no_clone "non-empty dir"

checkout="$TEST_ROOT/checkout"
mkdir -p "$checkout/.git"
output="$(run_step 0 "$checkout")"
grep -q 'already installed' <<<"$output" || fail "Existing checkout not reported: $output"
expect_no_clone "existing checkout"

dry="$TEST_ROOT/dry/rime"
output="$(run_step 1 "$dry")"
grep -qx "would run: git clone --depth 1 $URL $dry" <<<"$output" || fail "Unexpected dry run output: $output"
expect_no_clone "dry run"
[[ ! -e "$TEST_ROOT/dry" ]] || fail "Dry run created files"

echo "rime step test passed"
