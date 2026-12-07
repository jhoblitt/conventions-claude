package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A CI harness that checks plugins out inside the repository under review puts
// them below that repository's go.work, which lists none of their modules; go
// obeyed it, the build failed, and the launcher failed open in silence. The
// binary landing in the data directory is the only sign the build ran.
func TestLauncherBuildsBelowAForeignWorkspace(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "go.work"), []byte("go 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(workspace, "plugin", "hooks")
	if err := os.CopyFS(filepath.Join(hooks, "goconv-hook"), os.DirFS(".")); err != nil {
		t.Fatal(err)
	}
	launcher, err := os.ReadFile("../goconv-hook.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(hooks, "goconv-hook.sh"), launcher, 0o600); err != nil {
		t.Fatal(err)
	}

	edited := filepath.Join(t.TempDir(), "x.go")
	if err = os.WriteFile(edited, []byte("package x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(t.TempDir(), "go-conventions")

	cmd := exec.CommandContext(t.Context(), "bash", filepath.Join(hooks, "goconv-hook.sh"), "format")
	cmd.Stdin = strings.NewReader(`{"tool_name":"Write","tool_input":{"file_path":"` + edited + `"}}`)
	cmd.Env = append(os.Environ(),
		"CLAUDE_PLUGIN_ROOT="+filepath.Join(workspace, "plugin"),
		"CLAUDE_PLUGIN_DATA="+data,
		"GOCONV_HOOK=on",
		"GOWORK=",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the launcher must fail open: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(data, "hooks", "goconv-hook")); err != nil {
		t.Errorf("the launcher did not build the hook: %v\n%s", err, out)
	}
}
