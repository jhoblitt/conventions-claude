# Chat links

Owns how a repository, pull request, merge request, issue, security
advisory, or commit is referred to in a chat reply, whatever host serves
it. Runs under `SKILL.md`'s precedence and routing.

- Every mention in a chat reply's prose, tables, or lists — a repeat of
  one already linked included — is one Markdown link: the display text is
  the mention exactly as it would have been written bare, and the target is
  the page of the item the mention names —
  `[#42](https://github.com/o/r/pull/42)`,
  `[!42](https://gitlab.example/g/p/-/merge_requests/42)`,
  `[g/p](https://gitlab.example/g/p)`, and
  `[o/r#42](https://github.com/o/r/pull/42)`, because a mention that
  carries the repository name still names the pull request. A number named
  by a word is a mention too, its words kept as display text —
  `[PR 19017](https://github.com/o/r/pull/19017)` — and so is an
  advisory id or a commit hash, full or abbreviated:
  `[GHSA-3j49-9f97-2p49](https://github.com/o/r/security/advisories/GHSA-3j49-9f97-2p49)`,
  `[e62638171e](https://github.com/o/r/commit/e62638171e)`. A bare number
  or hash in a terminal is something the user has to go and look up; a
  link is the lookup done.
- The page each item lives at:

  | Host | Item | Its page |
  |---|---|---|
  | GitHub | pull request `#N` | `https://github.com/<owner>/<repo>/pull/N` |
  | GitHub | issue `#N` | `https://github.com/<owner>/<repo>/issues/N` |
  | GitHub | repository `<owner>/<repo>` | `https://github.com/<owner>/<repo>` |
  | GitHub | security advisory `GHSA-…` | `https://github.com/<owner>/<repo>/security/advisories/<id>` |
  | GitHub | commit `<sha>` | `https://github.com/<owner>/<repo>/commit/<sha>` |
  | GitLab | merge request `!N` | `https://<host>/<path>/-/merge_requests/N` |
  | GitLab | issue `#N` | `https://<host>/<path>/-/issues/N` |
  | GitLab | project `<path>` | `https://<host>/<path>` |
  | GitLab | commit `<sha>` | `https://<host>/<path>/-/commit/<sha>` |

  The `owner/repo` shape carries no host; the remote does. With remote
  `https://gitlab.com/g/p.git`, the project mention `g/p` is
  `[g/p](https://gitlab.com/g/p)`. A branch or file has no row:
  `g/p/cmd/main.go` is that project mention followed by a path, so it is
  `[g/p](https://gitlab.com/g/p)/cmd/main.go`, the path plain. An
  advisory links to the page of the repository it was filed against: the
  global `https://github.com/advisories/<id>` holds only the advisories
  GitHub has reviewed, so it is no substitute. A commit links by the hash
  as written — GitHub resolves an abbreviated one while it is unambiguous
  — and one on no pushed branch has no page and stays bare. A host canon adds only its
  host's rows; the rule and its table live here.
- The host and project path come from the repository the item was filed
  against: the upstream remote of the checkout under discussion, not a
  fork that only carries a pushed branch — or the name or URL the user
  gave. The host is the remote's hostname alone; userinfo in the URL
  (`oauth2:<token>@`) is not part of it and never appears in a link. No
  host is assumed: a self-hosted instance is whatever the remote names, a
  nested GitLab path (`group/subgroup/project`) is carried whole, and a
  mention whose host neither source supplies stays bare. A fact the remote
  cannot supply — which repository a project's shorthand name means —
  belongs to a rung above this canon, not here.
- A code span or fenced block is not prose: a `gh` command line, an import
  path, a diff shows verbatim, because a link inside it would corrupt what
  the block is quoting.
