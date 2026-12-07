package launcher_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The launcher ships beside the module, not in a package of it, so the specs
// find it by walking up from this one.
const launcherPath = "../../run.sh"

const (
	plugin = "go-conventions"
	tool   = "goconv-audit"
)

// fixture is the cli package's one-module repository, example.com/tiny.
const fixture = "../cli/testdata/repo"

type runResult struct {
	code   int
	stdout string
	stderr string
}

// environment is the developer's own without the two plugin variables, and
// with the binary cache moved under a temp directory named for the plugin, so
// no spec builds into the developer's real cache. Later entries win, so extra
// can put either variable back.
func environment(extra ...string) []string {
	GinkgoHelper()

	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "CLAUDE_PLUGIN_ROOT=") || strings.HasPrefix(kv, "CLAUDE_PLUGIN_DATA=")
	})
	env = append(env, "CLAUDE_PLUGIN_DATA="+filepath.Join(GinkgoT().TempDir(), plugin))

	return append(env, extra...)
}

// decoyRoot is shaped like another copy of the plugin: it carries the tool's
// command directory, with nothing in it to build, and a lint template that
// says only "decoy". A launcher that took its root from the environment would
// fail to build there; one that passed the environment's root on to the tool
// would print the decoy.
func decoyRoot() string {
	GinkgoHelper()

	root := GinkgoT().TempDir()
	Expect(os.MkdirAll(filepath.Join(root, "tools", "cmd", tool), 0o750)).To(Succeed())

	templates := filepath.Join(root, "skills", "go-conventions", "templates")
	Expect(os.MkdirAll(templates, 0o750)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(templates, ".golangci.yml"), []byte("decoy: true\n"), 0o600)).To(Succeed())

	return root
}

func launch(ctx SpecContext, script, dir string, env []string, args ...string) runResult {
	GinkgoHelper()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	code := 0
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		Expect(errors.As(err, &exitErr)).To(BeTrue(), "bash %s: %v: %s", script, err, stderr.String())
		code = exitErr.ExitCode()
	}

	return runResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// --emit-golangci prints a template the tool finds only through
// CLAUDE_PLUGIN_ROOT, so its output shows which root the launcher handed over.
var _ = Describe("the tools launcher", func() {
	var script, repo string

	BeforeEach(func() {
		var err error
		script, err = filepath.Abs(launcherPath)
		Expect(err).NotTo(HaveOccurred())

		repo, err = filepath.Abs(fixture)
		Expect(err).NotTo(HaveOccurred())
	})

	// What a skill's command meets in the Bash tool's shell (AGENTS.md,
	// Plugin tools).
	It("hands a tool its plugin root when CLAUDE_PLUGIN_ROOT is not in the environment", func(ctx SpecContext) {
		got := launch(ctx, script, GinkgoT().TempDir(), environment(),
			tool, "--emit-golangci", repo)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(ContainSubstring(`version: "2"`))
		Expect(got.stdout).To(ContainSubstring("example.com/tiny"))
	})

	It("builds from and hands over its own root when CLAUDE_PLUGIN_ROOT names another copy of the plugin", func(ctx SpecContext) {
		env := environment("CLAUDE_PLUGIN_ROOT=" + decoyRoot())

		got := launch(ctx, script, GinkgoT().TempDir(), env,
			tool, "--emit-golangci", repo)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(ContainSubstring(`version: "2"`))
	})

	It("finds its root when invoked by a relative path", func(ctx SpecContext) {
		got := launch(ctx, "run.sh", filepath.Dir(script), environment(),
			tool, "--emit-golangci", repo)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(ContainSubstring(`version: "2"`))
	})

	// With no directory argument the tool audits the working directory.
	It("runs the tool in the caller's working directory", func(ctx SpecContext) {
		got := launch(ctx, script, repo, environment(), tool, "--emit-golangci")

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(ContainSubstring("example.com/tiny"))
	})

	// A CI harness that checks plugins out inside the repository under review
	// puts them below that repository's go.work, which lists none of their
	// modules; go obeyed it, and no tool built.
	It("builds below a go.work that does not list its module", func(ctx SpecContext) {
		workspace := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(workspace, "go.work"), []byte("go 1.24\n"), 0o600)).To(Succeed())
		tools := filepath.Join(workspace, "plugin", "tools")
		Expect(os.CopyFS(tools, os.DirFS(filepath.Dir(script)))).To(Succeed())

		got := launch(ctx, filepath.Join(tools, "run.sh"), GinkgoT().TempDir(), environment("GOWORK="),
			tool, "--help")

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
	})

	It("exits 127 naming a tool it does not ship", func(ctx SpecContext) {
		got := launch(ctx, script, GinkgoT().TempDir(), environment(), "no-such-tool")

		Expect(got.code).To(Equal(127), "stdout: %s", got.stdout)
		Expect(got.stderr).To(ContainSubstring("unknown tool 'no-such-tool'"))
	})
})
