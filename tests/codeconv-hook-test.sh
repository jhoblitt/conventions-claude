#!/usr/bin/env bash
# End-to-end tests for the code-conventions hook launcher,
# hooks/codeconv-hook.sh.
#
#   bash tests/codeconv-hook-test.sh
#
# The Go module under hooks/codeconv-hook/ has its own `testing` suite; this
# one drives the LAUNCHER, which is where the hook's fail-open behaviour, the
# pre-build short circuit, and the stdin plumbing live -- none of which the Go
# tests can see.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
launcher="$root/plugins/code-conventions/hooks/codeconv-hook.sh"
[ -f "$launcher" ] || {
  printf 'missing launcher: %s\n' "$launcher" >&2
  exit 1
}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/codeconv-hook-test.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

shim="$tmp/bin"
mkdir -p "$shim"
p=$(command -v go) || {
  printf 'go is required and was not found on PATH\n' >&2
  exit 1
}
ln -s "$p" "$shim/go"

export PATH="$shim:/usr/bin:/bin"
export CGO_ENABLED=0
export CLAUDE_PLUGIN_ROOT="$root/plugins/code-conventions"
# Nothing may land in the developer's real cache, whichever branch of the
# launcher's cache selection runs.
export XDG_CACHE_HOME="$tmp/xdg"
CLAUDE_PLUGIN_DATA=$(mktemp -d "$tmp/code-conventions-XXXXXX")
export CLAUDE_PLUGIN_DATA

passed=0
failed=0

ok() {
  printf 'PASS %s\n' "$1"
  passed=$((passed + 1))
}

bad() {
  printf 'FAIL %s: %s\n' "$1" "$2"
  failed=$((failed + 1))
}

# The Stop payload for a reply. The replies here hold no character JSON would
# escape, so the text goes in as it is.
payload() {
  printf '{"hook_event_name":"Stop","stop_hook_active":%s,"last_assistant_message":"%s"}' "$1" "$2"
}

# Runs the launcher the way Claude Code does: the hook JSON on stdin, the mode
# as the only argument. Sets `out` and `status`.
run_hook() {
  status=0
  out=$(printf '%s' "$1" | bash "$launcher" stop) || status=$?
}

expect_silent() {
  local name=$1
  if [ "$status" -ne 0 ]; then
    bad "$name" "exit status $status, want 0"
    return
  fi
  if [ -n "$out" ]; then
    bad "$name" "stdout is $out, want empty"
    return
  fi
  ok "$name"
}

test_blocks_a_bare_mention() {
  local name=blocks_a_bare_mention
  run_hook "$(payload false 'Merged #42 and o/r#7.')"

  if [ "$status" -ne 0 ]; then
    bad "$name" "exit status $status, want 0"
    return
  fi
  case "$out" in
  *'"decision":"block"'*'names #42, #7 without a link'*"$CLAUDE_PLUGIN_ROOT/skills/code-conventions/references/chat-links.md"*)
    ok "$name"
    ;;
  *) bad "$name" "stdout is $out, want a block listing both numbers and the reference" ;;
  esac
}

test_silent_on_a_linked_mention() {
  local name=silent_on_a_linked_mention
  run_hook "$(payload false 'Merged [#42](https://github.com/o/r/pull/42).')"
  expect_silent "$name"
}

# The stop that follows a block must pass, or a mention the reply keeps bare
# holds the turn open for good.
test_silent_when_already_continuing() {
  local name=silent_when_already_continuing
  run_hook "$(payload true 'Merged #42.')"
  expect_silent "$name"
}

test_no_build_without_a_candidate() {
  local name=no_build_without_a_candidate
  local fresh
  fresh=$(mktemp -d "$tmp/code-conventions-fresh-XXXXXX")

  status=0
  out=$(payload false 'Nothing to link here.' |
    CLAUDE_PLUGIN_DATA="$fresh" bash "$launcher" stop) || status=$?

  if [ "$status" -ne 0 ] || [ -n "$out" ]; then
    bad "$name" "exit status $status, stdout $out; want 0 and empty"
    return
  fi
  # The point of the pre-filter: nearly every reply names nothing, and none of
  # them may cost a build.
  if [ -n "$(find "$fresh" -type f -print -quit)" ]; then
    bad "$name" "the launcher built into $fresh for a reply with no candidate"
    return
  fi
  ok "$name"
}

# A payload that spells `#` as an escape is one the pre-filter cannot read
# literally; it must fall through to the binary, which unescapes the JSON
# properly -- declining on it would be a silent false negative.
test_reads_an_escaped_mention() {
  local name=reads_an_escaped_mention reply
  # printf turns \134 into the backslash, so the payload spells the `#` as a
  # JSON unicode escape and holds no literal one.
  reply=$(printf 'Merged \134u002342.')
  case "$reply" in
  *'#'*)
    bad "$name" "the reply $reply holds a literal #, so the escape is not under test"
    return
    ;;
  esac
  run_hook "$(payload false "$reply")"

  if [ "$status" -ne 0 ]; then
    bad "$name" "exit status $status, want 0"
    return
  fi
  case "$out" in
  *'"decision":"block"'*'names #42 without a link'*) ok "$name" ;;
  *) bad "$name" "stdout is $out, want a block naming #42" ;;
  esac
}

# Exit 2 from a Stop hook is Claude Code's BLOCKING status, and what a Go
# panic exits with: a binary that panics must not hold every turn open.
test_a_failing_binary_does_not_block_the_stop() {
  local name=a_failing_binary_does_not_block_the_stop stub
  stub=$(mktemp -d "$tmp/code-conventions-stub-XXXXXX")
  mkdir -p "$stub/hooks"
  printf '#!/bin/sh\nprintf "boom\\n" >&2\nexit 2\n' >"$stub/hooks/codeconv-hook"
  chmod +x "$stub/hooks/codeconv-hook"

  status=0
  out=$(payload false 'Merged #42.' |
    CLAUDE_PLUGIN_DATA="$stub" bash "$launcher" stop 2>/dev/null) || status=$?

  if [ "$status" -ne 0 ]; then
    bad "$name" "exit status $status, want 0 -- 2 blocks the stop"
    return
  fi
  if [ -n "$out" ]; then
    bad "$name" "stdout is $out, want empty -- the stub printed none"
    return
  fi
  ok "$name"
}

test_kill_switch_silences_the_hook() {
  local name=kill_switch_silences_the_hook
  status=0
  out=$(payload false 'Merged #42.' |
    CODECONV_HOOK=off bash "$launcher" stop) || status=$?
  expect_silent "$name"
}

test_an_unknown_mode_is_silent() {
  local name=an_unknown_mode_is_silent
  status=0
  out=$(payload false 'Merged #42.' | bash "$launcher" session-start) || status=$?
  expect_silent "$name"
}

test_blocks_a_bare_mention
test_silent_on_a_linked_mention
test_silent_when_already_continuing
test_no_build_without_a_candidate
test_reads_an_escaped_mention
test_a_failing_binary_does_not_block_the_stop
test_kill_switch_silences_the_hook
test_an_unknown_mode_is_silent

printf '\n%d passed, %d failed\n' "$passed" "$failed"
[ "$failed" -eq 0 ]
