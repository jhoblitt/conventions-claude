package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gitRepo builds a repository holding one commit a remote-tracking ref
// contains and one that none does, and returns abbreviations of those two
// commits and of the second commit's tree.
func gitRepo(t *testing.T) (dir, pushed, local, tree string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")

	dir = t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}

	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "pushed")
	pushed = run("rev-parse", "HEAD")
	run("update-ref", "refs/remotes/origin/main", pushed)
	run("commit", "-q", "--allow-empty", "-m", "local")
	local = run("rev-parse", "HEAD")
	tree = run("rev-parse", "HEAD^{tree}")
	return dir, pushed[:10], local[:10], tree[:10]
}

func TestDropUnlinkable(t *testing.T) {
	dir, pushed, local, tree := gitRepo(t)
	const elsewhere = "abc1234def"

	mentions := []mention{
		{text: "#42"},
		{text: pushed, commit: true},
		{text: local, commit: true},
		{text: tree, commit: true},
		{text: elsewhere, commit: true},
	}

	tests := []struct {
		name string
		cwd  string
		want []string
	}{
		{name: "in the repository", cwd: dir, want: []string{"#42", pushed, elsewhere}},
		{name: "outside any repository", cwd: t.TempDir(), want: texts(mentions)},
		{name: "a relative cwd is not trusted", cwd: ".", want: texts(mentions)},
		{name: "no cwd", cwd: "", want: texts(mentions)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := texts(dropUnlinkable(t.Context(), tt.cwd, mentions))
			if !slices.Equal(got, tt.want) {
				t.Errorf("dropUnlinkable(%q) = %q, want %q", tt.cwd, got, tt.want)
			}
		})
	}
}

// A partial clone fetches a missing object from its promisor remote on
// lookup, through transport config the repository chooses. The check must
// never do that: the object stays missing, and the hash stays reported.
func TestDropUnlinkableNeverFetches(t *testing.T) {
	server, _, _, _ := gitRepo(t)
	git := func(dir string, args ...string) (string, error) {
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	mustGit := func(dir string, args ...string) string {
		t.Helper()
		out, err := git(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return out
	}

	if err := os.WriteFile(filepath.Join(server, "f"), []byte("payload\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustGit(server, "add", "f")
	mustGit(server, "commit", "-q", "-m", "blob")
	mustGit(server, "config", "uploadpack.allowFilter", "true")
	blob := mustGit(server, "rev-parse", "HEAD:f")

	client := filepath.Join(t.TempDir(), "client")
	mustGit(server, "clone", "-q", "--no-checkout", "--filter=blob:none", "file://"+server, client)
	if _, err := git(client, "--no-lazy-fetch", "cat-file", "-e", blob); err == nil {
		t.Fatal("the clone already holds the blob, so a fetch is not under test")
	}

	got := texts(dropUnlinkable(t.Context(), client, []mention{{text: blob, commit: true}}))
	if !slices.Equal(got, []string{blob}) {
		t.Errorf("dropUnlinkable = %q, want the unsettled hash kept", got)
	}
	if _, err := git(client, "--no-lazy-fetch", "cat-file", "-e", blob); err == nil {
		t.Error("the check fetched the missing blob from the promisor remote")
	}
}

func TestDropUnlinkableWithoutCommits(t *testing.T) {
	mentions := []mention{{text: "#42"}, {text: "GHSA-3j49-9f97-2p49"}}
	if got := dropUnlinkable(t.Context(), "/nonexistent", mentions); !slices.Equal(texts(got), texts(mentions)) {
		t.Errorf("dropUnlinkable = %q, want %q", texts(got), texts(mentions))
	}
}
