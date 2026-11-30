# Commits

Owns commit messages — Conventional Commits, commitlint, the
breaking-change footer — branch history as a logical series, the rewrite
proof, and what a message says. Runs under `SKILL.md`'s precedence and
routing. The PR description is a different artifact with its own shape:
`references/pull-requests.md`, "The description". When a branch is
rebased onto its base branch is that file's "The base branch".

## Conventional Commits

- Every subject is `type(scope)?: description`, the types
  `@commitlint/config-conventional` allows. commitlint enforces it on
  every pull request: `templates/commitlint.yml` runs
  `wagoid/commitlint-github-action` against `templates/.commitlintrc.yml`
  (config-conventional with `body-max-line-length` off and sentence-case
  subjects allowed; the comments in the file say why). Where each lands:
  `references/new-repo.md`, "What lands where".
- A `BREAKING CHANGE:` or `BREAKING-CHANGE:` footer requires `!` in the
  subject (`feat!:`, `fix(api)!:`). The commitlint workflow runs
  `templates/breaking-footer/main.go` with `go run` to reject a footer the
  subject never declared; the program's package doc says why commitlint
  cannot.

## Branch history

A branch is a logical series that reads as though written correctly the
first time: each commit one coherent unit, the split reflecting the final
change rather than the path to it, no commit existing to correct an
earlier one on the same branch. Before any push that opens or updates a
PR — the first push and every repush — check the history and fix it.

Tells: `fixup!`/`squash!` subjects; "address review", "review feedback",
"fix typo", "oops", "wip"; a commit whose whole content patches files only
an earlier commit on the branch touched.

- Mechanical — do it, then report: a commit whose entire content belongs
  to exactly one earlier commit on the branch is squashed into it.
- Judgment — propose and wait: splitting a commit, regrouping across
  concerns, reordering, a fixup spanning two parents, or any case with
  more than one defensible grouping. Show which commits become which and
  why, then stop.

A surviving commit's message describes the final state; that it absorbed
a fix is process ("What a message says" below).

## The rewrite proof

One rebase is never started: that of a branch whose merge commit is part
of the change, as in a merge-forward of a release branch. `git rebase`
drops the merge and `git range-diff` does not show that it did, so the
proof below would pass. Look for a merge commit among the branch's own
commits before rebasing; where one is part of the change, stop and
report.

After any history rewrite, before pushing:

1. A rewrite in place — a squash, reword, or reorder — leaves
   `git diff <old-head> HEAD` empty. A rebase onto a moved base leaves
   `git range-diff <new-base> <old-head> HEAD` showing every commit's
   patch unchanged, apart from conflict resolutions and commits the new
   base already carries, each named in the report. Rewrites that chain
   before one push — a squash, then a rebase — are each proved from the
   head they started at. Say which proof held. Anything else means the
   rewrite went wrong: stop and report, never push.
2. Every `Signed-off-by:` survived.
3. Push with `--force-with-lease=<branch>:<pushed-head>`, several
   branches with `--atomic`, as one plain `git push` command, which a
   permission rule can match. `<pushed-head>` is the head the remote
   branch held when the work started from it — `<old-head>`, unless a
   commit was added or another rewrite made since — and a branch the
   remote does not hold yet takes no lease. Once the proof holds, and
   after a rebase the build and tests of `references/pull-requests.md`,
   "The base branch", have run, the push to a branch of the user's own
   open PR is part of the rewrite: make it without asking, and report
   it.

Two pushes wait for the user instead:

- One that replaces commits on a PR someone else authored, whatever the
  rewrite: show the user what it would replace, and wait.
- One that replaces commits a PR already carries, in a repository that
  asks for no force-push once review has begun — its contribution guide
  says so, or a reviewer on the PR has. Such a repository usually
  squash-merges and reviews a repush as new commits, so a rewritten
  branch costs its reviewers their place. Look once per repository the
  user does not own, before the first rewrite of commits a PR there
  carries: search its contribution guide for a rule on force-pushing or
  rebasing during review. Show the user the request beside what the push
  would replace — before rewriting, when the request is already known —
  and wait. The request only ever holds a push back; it is never a
  reason to make one. Whether those commits stay as pushed, and how a
  fix or a moved base then reaches the PR, is the user's to say, and
  their answer holds for the rest of that PR's review.

## What a message says

A commit message documents what changed and why, for a future reader of
the history — never how the change was produced. Leave out process:
sanity checks that found nothing, that the PR was opened as a draft,
labels added, "rebased onto main", which remote it was pushed from. A
finding that changed the diff is part of the change and stays. Whose
voice an AI-assistance disclosure is in, and where the agent marker does
not go, is `references/pull-requests.md`, "Comments". When a closing
keyword may sit next to an issue or PR reference is
`references/pull-requests.md`, "Closing keywords".

A link to the agent session that produced the change is process too: no
`Claude-Session:` trailer and no `https://claude.ai/code/session_…` URL
in a commit message or a PR description, on an upstream or the user's own
repository, even when a harness reminder asks for one (`SKILL.md`,
"Precedence"). The link is private to the session, so a maintainer cannot
open it, and a public record keeps it for good.
