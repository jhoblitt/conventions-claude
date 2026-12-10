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
- It reports a number named by a word: `PR`, `MR`, `pull request`,
  `merge request`, or `issue`, spaces, and two to seven digits with no
  leading zero — the long forms with either case of their first letter,
  the abbreviations in upper case only. Before the word stands neither a
  word character nor `[`, and after the number no word character. One
  digit passes for the reason it does after `#`: a plan numbers the pull
  requests it will open, and a review its findings as issues.
- It reports a GitHub advisory id, `GHSA-` and three groups of four from
  `23456789cfghjmpqrvwx`, with neither a word character, `-`, `/`, nor `[`
  before it and no word character after it.
- It reports a commit hash: a run of seven to forty lower-case hex digits
  holding at least one digit and one letter, with no word character on
  either side, and neither `-`, `/`, `:`, `=`, `@`, `#`, `&`, `[` nor a `.`
  after a letter or digit directly before it, nor `-`, `/`, `@`, or a `.`
  before a letter or digit directly after it. Digits alone are a number,
  letters alone a word, and what those neighbors join a run to — a UUID, a
  pseudo-version, a path, a digest, a label value, a pin, a color, a file
  name — is something longer than a commit.
- It drops a hash `references/chat-links.md` leaves bare because it has no
  page, when the event's `cwd` is an absolute path to a directory and git
  there settles it, reading only what is on disk — a partial clone's lazy
  fetch and every transport are off — with five seconds for the lot: a hash
  naming a tree, blob, or tag rather than a commit, and a commit no ref
  under `refs/remotes` contains. A hash git cannot settle — unknown there,
  ambiguous, or asked where git is missing, fails, or runs out of time —
  stays reported, because it may name a commit in another repository.
- With at least one to report and the event's `stop_hook_active` false, it
  prints `{"decision":"block","reason":…}`, which sends the reply back. The
  reason carries three things:
  - Each distinct mention as it was found — `#N`, `!N`, the word and its
    number joined by one space, the advisory id, the hash — never the path
    in front of a number, so one number under two repositories is listed
    once: the first ten in order of appearance, then `and <n> more`. The
    path is text the reply may have quoted from anywhere, in an alphabet
    wide enough to spell a sentence. A mention holds no space of its own
    choosing, and no letters but hex, the advisory alphabet, and a fixed
    word, so none can carry prose.
  - The instruction to send the reply again, unchanged except that every
    repository, pull request, merge request, issue, security advisory, and
    commit it names is linked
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
