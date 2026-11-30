// Command codeconv-hook backs the code-conventions plugin's Claude Code hook.
// It is invoked by hooks/codeconv-hook.sh with the event's JSON on stdin and
// one argument:
//
//	stop  Stop -- when the reply that is ending names a pull request, merge
//	      request, or issue without linking it, block the stop once and
//	      list the numbers.
//
// It fails open as AGENTS.md, Plugin tools, sets for a hook binary: one that
// cannot do its job must not hold a session's turn open. A hook's stdout is a
// channel to the model, not a place to complain.
//
// The reason it emits is shape-constrained rather than fenced. Of the reply,
// only `#` or `!` and up to seven digits per mention reach it; the reference's
// path is used only when it passes a charset check and names a file. Neither
// can spell a sentence, so neither the reply's prose nor the environment has
// a route into the model's context through this hook.
//
// Spec: skills/code-conventions/references/hook.md
// Callers: hooks/hooks.json
package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	modeStop = "stop"

	// A reply is small; the cap only keeps an unbounded stdin from becoming
	// unbounded memory.
	maxInput = 16 << 20

	maxListed = 10

	referenceByName = "code-conventions' references/chat-links.md"
)

var safePathRE = regexp.MustCompile(`^/[A-Za-z0-9_.~@+/\-]+$`)

type hookInput struct {
	StopHookActive       bool   `json:"stop_hook_active"`
	LastAssistantMessage string `json:"last_assistant_message"`
}

type hookOutput struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func main() {
	if len(os.Args) != 2 {
		return
	}

	run(os.Args[1], os.Stdin, os.Stdout)
}

func run(mode string, stdin io.Reader, stdout io.Writer) {
	if mode != modeStop {
		return
	}

	var in hookInput
	if err := json.NewDecoder(io.LimitReader(stdin, maxInput)).Decode(&in); err != nil {
		return
	}

	// The harness sets stop_hook_active on the stop that follows a block.
	// Letting that one through, whatever the second reply holds, is what
	// bounds the hook to one extra round trip a turn.
	if in.StopHookActive {
		return
	}

	numbers := bareMentions(in.LastAssistantMessage)
	if len(numbers) == 0 {
		return
	}

	_ = json.NewEncoder(stdout).Encode(hookOutput{ //nolint:errcheck // fail open: a failed write to a hook's only channel has nowhere to be reported.
		Decision: "block",
		Reason:   blockReason(numbers, referencePath(os.Getenv("CLAUDE_PLUGIN_ROOT"))),
	})
}

func blockReason(numbers []string, reference string) string {
	listed := strings.Join(numbers[:min(len(numbers), maxListed)], ", ")
	if more := len(numbers) - maxListed; more > 0 {
		listed += " and " + strconv.Itoa(more) + " more"
	}

	return "The reply that just ended names " + listed + " without a link. " +
		"Send it again, unchanged except that every repository, pull request, merge request, and issue it names " +
		"is linked as " + reference + " sets out; read that file first unless it is already in context. " +
		"One listed here that is none of those stays as written, and if none of them can be linked, " +
		"say so in one line instead of resending."
}

// referencePath names the reference for the model: by path when the plugin
// root holds it, so the model can read it without the skill loaded, and by
// name otherwise. The charset check comes first because the root arrives from
// the environment and ends up in the model's context.
func referencePath(root string) string {
	if !safePathRE.MatchString(root) {
		return referenceByName
	}

	path := filepath.Join(root, "skills", "code-conventions", "references", "chat-links.md")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() { //nolint:gosec // G703: a fixed suffix under the plugin root the harness set, only tested for existence.
		return referenceByName
	}
	return path
}
