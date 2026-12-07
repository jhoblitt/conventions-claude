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
	plugin = "github-conventions"
	tool   = "ghconv-closekw"
)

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
// command directory, with nothing in it to build, so a launcher that took its
// root from the environment would get past the unknown-tool check and fail.
func decoyRoot() string {
	GinkgoHelper()

	root := GinkgoT().TempDir()
	Expect(os.MkdirAll(filepath.Join(root, "tools", "cmd", tool), 0o750)).To(Succeed())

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

var _ = Describe("the tools launcher", func() {
	const scan = "description:1: Closes #1\n1 matches\n"

	var script, description string

	BeforeEach(func() {
		var err error
		script, err = filepath.Abs(launcherPath)
		Expect(err).NotTo(HaveOccurred())

		description = filepath.Join(GinkgoT().TempDir(), "description.md")
		Expect(os.WriteFile(description, []byte("Closes #1\n"), 0o600)).To(Succeed())
	})

	// What a skill's command meets in the Bash tool's shell (AGENTS.md,
	// Plugin tools).
	It("runs a tool when CLAUDE_PLUGIN_ROOT is not in the environment", func(ctx SpecContext) {
		got := launch(ctx, script, GinkgoT().TempDir(), environment(),
			tool, "--description", description)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(Equal(scan))
	})

	It("builds from its own root when CLAUDE_PLUGIN_ROOT names another copy of the plugin", func(ctx SpecContext) {
		env := environment("CLAUDE_PLUGIN_ROOT=" + decoyRoot())

		got := launch(ctx, script, GinkgoT().TempDir(), env,
			tool, "--description", description)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(Equal(scan))
	})

	It("finds its root when invoked by a relative path", func(ctx SpecContext) {
		got := launch(ctx, "run.sh", filepath.Dir(script), environment(),
			tool, "--description", description)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(Equal(scan))
	})

	It("runs the tool in the caller's working directory", func(ctx SpecContext) {
		got := launch(ctx, script, filepath.Dir(description), environment(),
			tool, "--description", filepath.Base(description))

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(Equal(scan))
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
			tool, "--description", description)

		Expect(got.code).To(Equal(0), "stderr: %s", got.stderr)
		Expect(got.stdout).To(Equal(scan))
	})

	It("exits 127 naming a tool it does not ship", func(ctx SpecContext) {
		got := launch(ctx, script, GinkgoT().TempDir(), environment(), "no-such-tool")

		Expect(got.code).To(Equal(127), "stdout: %s", got.stdout)
		Expect(got.stderr).To(ContainSubstring("unknown tool 'no-such-tool'"))
	})
})
