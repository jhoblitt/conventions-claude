package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// gitTimeout bounds all the git one stop runs, well inside the hook's own
// 30s: a slow repository costs a check, never a held turn.
const gitTimeout = 5 * time.Second

// dropUnlinkable removes each commit mention that the repository at cwd
// shows has no page: a hash naming a tree, blob, or tag rather than a
// commit, and a commit no remote-tracking ref contains. A hash git cannot
// settle — unknown here, ambiguous, or asked about where git fails — stays,
// since it may name a commit in another repository.
func dropUnlinkable(ctx context.Context, cwd string, mentions []mention) []mention {
	var hashes []string
	for _, m := range mentions {
		if m.commit {
			hashes = append(hashes, m.text)
		}
	}
	if len(hashes) == 0 || !filepath.IsAbs(cwd) {
		return mentions
	}
	if info, err := os.Stat(cwd); err != nil || !info.IsDir() {
		return mentions
	}

	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()

	types := objectTypes(ctx, cwd, hashes)
	kept := mentions[:0:0]
	for _, m := range mentions {
		if m.commit && !linkable(ctx, cwd, m.text, types) {
			continue
		}
		kept = append(kept, m)
	}
	return kept
}

func linkable(ctx context.Context, cwd, hash string, types map[string]string) bool {
	kind, known := types[hash]
	if !known {
		return true
	}
	if kind != "commit" {
		return false
	}

	out, err := git(ctx, cwd, "", "for-each-ref", "--count=1", "--format=x", "--contains", hash, "refs/remotes")
	return err != nil || len(bytes.TrimSpace(out)) > 0
}

// objectTypes asks git, in one call, what object each hash names. A hash git
// reports missing or ambiguous is left out, as is every hash when git fails.
func objectTypes(ctx context.Context, cwd string, hashes []string) map[string]string {
	out, err := git(ctx, cwd, strings.Join(hashes, "\n")+"\n", "cat-file", "--batch-check=%(objecttype)")
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != len(hashes) {
		return nil
	}
	types := make(map[string]string, len(hashes))
	for i, line := range lines {
		if !strings.HasPrefix(line, hashes[i]+" ") {
			types[hashes[i]] = line
		}
	}
	return types
}

// git runs one git command in dir that reads only what is on disk. In a
// partial clone, looking up a missing object fetches it from the promisor
// remote, through transport config the repository at dir chooses — a write,
// an outbound request, and a command that config can name. --no-lazy-fetch
// stops that, and an older git that rejects the flag fails the check, which
// keeps every hash. The empty protocol allowlist backs it: no transport is
// left to reach a remote with.
func git(ctx context.Context, dir, stdin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-lazy-fetch", "-C", dir}, args...)...) //nolint:gosec // G204: a fixed binary; the arguments are literals and hashes commitRE limited to hex.
	cmd.Env = append(os.Environ(),
		"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=none", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	cmd.Stdin = strings.NewReader(stdin)
	// A child git spawns holds the output pipe open past the kill; without
	// this, Output waits for it however long the context allowed.
	cmd.WaitDelay = time.Second
	return cmd.Output()
}
