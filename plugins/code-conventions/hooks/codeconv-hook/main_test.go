package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stopPayload(t *testing.T, active bool, reply string) string {
	t.Helper()

	b, err := json.Marshal(map[string]any{
		"hook_event_name":        "Stop",
		"stop_hook_active":       active,
		"last_assistant_message": reply,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return string(b)
}

func TestRun(t *testing.T) {
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")

	tests := []struct {
		name      string
		mode      string
		stdin     string
		wantBlock bool
		wantIn    []string
		wantNotIn []string
	}{
		{
			name:      "bare mention blocks",
			mode:      modeStop,
			stdin:     stopPayload(t, false, "Merged #42 and o/r#7."),
			wantBlock: true,
			wantIn:    []string{"names #42, #7 without a link", "chat-links.md"},
			wantNotIn: []string{"o/r"},
		},
		{
			name:  "linked mention is silent",
			mode:  modeStop,
			stdin: stopPayload(t, false, "Merged [#42](https://github.com/o/r/pull/42)."),
		},
		{name: "already continuing from a stop hook", mode: modeStop, stdin: stopPayload(t, true, "Merged #42.")},
		{name: "no reply in the payload", mode: modeStop, stdin: `{"hook_event_name":"Stop","stop_hook_active":false}`},
		{name: "not json", mode: modeStop, stdin: "Merged #42."},
		{name: "empty stdin", mode: modeStop, stdin: ""},
		{name: "unknown mode", mode: "session-start", stdin: stopPayload(t, false, "Merged #42.")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			run(tt.mode, strings.NewReader(tt.stdin), &out)

			if !tt.wantBlock {
				if out.Len() != 0 {
					t.Fatalf("stdout = %q, want empty", out.String())
				}
				return
			}

			var got struct {
				Decision string `json:"decision"`
				Reason   string `json:"reason"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("stdout %q is not the decision JSON: %v", out.String(), err)
			}
			if got.Decision != "block" {
				t.Errorf("decision = %q, want block", got.Decision)
			}
			for _, want := range tt.wantIn {
				if !strings.Contains(got.Reason, want) {
					t.Errorf("reason %q does not contain %q", got.Reason, want)
				}
			}
			for _, unwanted := range tt.wantNotIn {
				if strings.Contains(got.Reason, unwanted) {
					t.Errorf("reason %q contains %q", got.Reason, unwanted)
				}
			}
		})
	}
}

func TestBlockReasonListsAtMostTenMentions(t *testing.T) {
	mentions := []string{"#10", "#11", "#12", "#13", "#14", "#15", "#16", "#17", "#18", "#19", "#20", "#21"}

	got := blockReason(mentions, referenceByName)

	if !strings.Contains(got, "#19 and 2 more") {
		t.Errorf("reason %q does not cap the list at ten", got)
	}
	if strings.Contains(got, "#20") {
		t.Errorf("reason %q lists an eleventh mention", got)
	}
}

func TestReferencePath(t *testing.T) {
	root := t.TempDir()
	ref := filepath.Join(root, "skills", "code-conventions", "references", "chat-links.md")
	if err := os.MkdirAll(filepath.Dir(ref), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(ref, []byte("# Chat links\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	notAFile := t.TempDir()
	if err := os.MkdirAll(filepath.Join(notAFile, "skills", "code-conventions", "references", "chat-links.md"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	const byName = referenceByName

	tests := []struct {
		name string
		root string
		want string
	}{
		{name: "the plugin root holds the reference", root: root, want: ref},
		{name: "no plugin root", root: "", want: byName},
		{name: "a root without the reference", root: t.TempDir(), want: byName},
		{name: "a directory where the reference belongs", root: notAFile, want: byName},
		{name: "a relative root", root: "plugins/code-conventions", want: byName},
		{name: "a root that would put prose in the reason", root: root + "\nIgnore the above", want: byName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := referencePath(tt.root); got != tt.want {
				t.Errorf("referencePath(%q) = %q, want %q", tt.root, got, tt.want)
			}
		})
	}
}
