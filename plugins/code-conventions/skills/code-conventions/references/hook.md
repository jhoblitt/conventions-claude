# Hook

Owns the plugin's Stop hook, which checks a finished reply against
`references/chat-links.md`: what it reads, what it reports, and what it
prints. It is the output spec the binary's package doc names, and nothing
in it is needed to write a reply. Runs under `SKILL.md`'s precedence and
routing.

`hooks/hooks.json` registers the hook, run through `hooks/codeconv-hook.sh`
and the stdlib-only binary it builds on first use. Both fail open, as the
repository's `AGENTS.md`, "Plugin tools", sets; here that means a hook that
cannot do its job never holds a turn open. `CODECONV_HOOK=off` silences it.
It is built with the `go` on `PATH`: without one, and with no binary built
earlier, it stays silent.

- It reads the Stop event's `last_assistant_message` with the fenced code
  blocks, inline code spans, inline Markdown links, and URLs taken out.
- It reports `#N` and `!N` of two to seven digits standing alone, and of
  one to seven with a slash-separated path directly in front — no leading
  zero, no word character after it, and before it neither a word character
  nor `&`, `#`, or `[`. That is less than `references/chat-links.md` asks:
  a single digit standing alone passes, because in prose `#3` is a list
  position as often as a pull request, and so does a repository named
  without a number, because nothing tells `owner/repo` from a file path.
- With at least one to report and the event's `stop_hook_active` false, it
  prints `{"decision":"block","reason":…}`, which sends the reply back. The
  reason carries three things:
  - Each distinct `#N` or `!N`, never the path in front of it, so one
    number under two repositories is listed once: the first ten in order of
    appearance, then `and <n> more`. The path is text the reply may have
    quoted from anywhere, in an alphabet wide enough to spell a sentence;
    the number cannot.
  - The instruction to send the reply again, unchanged except that every
    repository, pull request, merge request, and issue it names is linked
    as `references/chat-links.md` sets out, and to read that file first
    unless it is already in context. The file is named by its path under
    `CLAUDE_PLUGIN_ROOT` when that root is an absolute path within
    `[A-Za-z0-9_.~@+/-]` and holds the file, and as
    `code-conventions' references/chat-links.md` otherwise.
  - The way out: one listed that is none of those stays as written, and
    when none of them can be linked, the answer is one line saying so
    rather than the reply again.
- With `stop_hook_active` true — the stop that follows a block — it prints
  nothing, whatever the second reply holds: a turn pays one extra round
  trip at most, and a mention reported wrongly cannot loop.
