#!/usr/bin/env bash
# Build-on-first-use launcher for the hook binary in hooks/codeconv-hook/.
#
#   codeconv-hook.sh stop        (the hook JSON on stdin)
#
# The launcher contract -- and the rule that a HOOK launcher is the one that
# fails open -- is AGENTS.md, Plugin tools. Every failure path here exits 0 in
# silence: a broken build must never hold a session's turn open.
#
# The hook runs every time a turn ends, so the work is ordered by what it
# costs. stdin is read once and grepped for a shape that could possibly
# produce output -- a `#` or `!` in front of a digit, `GHSA-`, a word such as
# `PR` in front of a number, a run of seven hex digits; only a payload that
# survives that reaches a build, and only then the binary, which parses the
# JSON properly. The grep never decides to ACT -- it only ever declines, and
# only on a payload it can read literally. One that spells `#` or `!` as a \u
# escape falls through to the binary, so a value the grep cannot read costs a
# build, never an answer.
#
# Every payload carries the session id, a UUID, in two fields; its runs of
# hex would let every payload through, so UUIDs are cut out first. The binary
# never takes a UUID for a commit, so the cut cannot hide one.
#
# The binary's exit status is discarded and this script always exits 0. Exit 2
# from a Stop hook is Claude Code's BLOCKING status, and 2 is what a Go panic
# exits with: propagating it would turn a panic in the binary into a hook that
# refuses to let any turn end. The binary blocks only through the JSON it
# prints.
#
# Correctness under parallel hooks comes from the per-PID temp plus atomic mv;
# flock, where present, only dedupes the work.
#
# The kill switch is checked here and not in Go: the escape hatch for a broken
# hook cannot live inside the artifact whose build may be what broke.
set -uo pipefail

[ "${CODECONV_HOOK:-on}" = "off" ] && exit 0

mode=${1:-}
case "$mode" in
stop) ;;
*) exit 0 ;;
esac

stdin=$(cat)

probe=$(printf '%s' "$stdin" |
  sed -E 's/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}//g')
# A here-string and not a pipe: under pipefail, grep -q exiting on its first
# match can kill the writer with SIGPIPE and fail the pipeline it matched.
grep -qE '[#!][0-9]|\\u002[13]|GHSA-|(PR|MR|[Rr]equest|[Ii]ssue) +[1-9]|[0-9a-f]{7}' <<<"$probe" ||
  exit 0

src="${CLAUDE_PLUGIN_ROOT:-}/hooks/codeconv-hook"
[ -n "${CLAUDE_PLUGIN_ROOT:-}" ] && [ -d "$src" ] || exit 0

# The binary lives in the per-plugin data directory, never in
# CLAUDE_PLUGIN_ROOT: the cache is a per-version directory that moves on every
# update and can be reaped mid-session. Data outlives versions, and a fresh
# version clone carries fresh mtimes, so the staleness check below rebuilds
# after an update on its own.
#
# Which basename that directory must carry is the contract cited above: a
# shell this is run from by hand may hold ANOTHER installed plugin's directory
# in CLAUDE_PLUGIN_DATA. The name is a literal here rather than parsed
# out of .claude-plugin/plugin.json -- sed would silently pick author.name if
# the keys were reordered.
plugin=code-conventions
data="${XDG_CACHE_HOME:-${HOME:-}/.cache}/conventions-claude/$plugin"
if [ -n "${CLAUDE_PLUGIN_DATA:-}" ]; then
  case "$(basename "$CLAUDE_PLUGIN_DATA")" in
  "$plugin" | "$plugin"-*) data="$CLAUDE_PLUGIN_DATA/hooks" ;;
  esac
fi
bin="$data/codeconv-hook"

stale() {
  [ ! -x "$bin" ] && return 0
  # The parens matter: without them -o binds looser than the implicit -a and
  # every .go file matches regardless of mtime, so the hook rebuilds on every
  # single invocation.
  [ -n "$(find "$src" -maxdepth 1 \( -name '*.go' -o -name go.mod \) \
    -newer "$bin" -print -quit 2>/dev/null)" ]
}

# A failed build must not retry on every turn. The marker pins the source
# fingerprint it failed on: a source change re-arms immediately (the dev
# iterating on a fix), expiry re-arms after transient toolchain trouble.
# Success removes it.
build() {
  local marker="$bin.buildfail" fp
  # The hook has a 30s timeout; a build killed by it would otherwise leave
  # $bin.tmp.$$ in the data directory forever.
  trap 'rm -f "$bin.tmp.$$"' EXIT
  fp=$(cat "$src"/go.mod "$src"/*.go 2>/dev/null | cksum)
  if [ -f "$marker" ] && [ "$(cat "$marker" 2>/dev/null)" = "$fp" ] &&
    [ -z "$(find "$marker" -mmin +60 -print 2>/dev/null)" ]; then
    return 1
  fi
  # Why GOWORK=off, and why on this command alone: AGENTS.md, Plugin tools.
  if (cd "$src" && GOWORK=off go build -o "$bin.tmp.$$" .) >/dev/null 2>&1 &&
    mv -f "$bin.tmp.$$" "$bin" 2>/dev/null; then
    rm -f "$marker"
    return 0
  fi
  rm -f "$bin.tmp.$$"
  printf '%s' "$fp" >"$marker" 2>/dev/null
  return 1
}

if stale; then
  command -v go >/dev/null 2>&1 || exit 0
  mkdir -p "$data" 2>/dev/null || exit 0
  if command -v flock >/dev/null 2>&1; then
    exec 9>"$bin.lock" || exit 0
    flock 9 || exit 0
    if stale; then
      build || exit 0
    fi
    exec 9>&-
  else
    build || exit 0
  fi
fi

printf '%s' "$stdin" | "$bin" "$mode"
exit 0
