package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentInstructions(t *testing.T) {
	const report = "specification/systems/booking-desk/booking-desk.system.spec-report.md"
	const guidance = "## System specification"
	for _, tc := range []struct {
		name, before string
		add          bool
	}{
		{"empty", "", true},
		{"line endings", "## Process\r\n\r\nFollow the checklist.", true},
		{"fenced example", "```md\n## System specification\n```\n", true},
		{"existing heading", "# System specification\nOur own workflow.\n", false},
		{"existing link", "See [our decision](" + report + "#decision).\n", false},
		{"possible alias", "shared/instructions.md", false},
		{"unclosed fence", "Instructions\n\n```md\n", false},
		{"unclosed comment", "<!-- draft\n", false},
		{"invalid text", "abc\xff", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "AGENTS.md")
			if err := os.WriteFile(file, []byte(tc.before), 0600); err != nil {
				t.Fatal(err)
			}
			project, err := Start(root, "Booking desk", "hotel")
			if err != nil {
				t.Fatal(err)
			}
			if project.AddAgentInstructions() != tc.add || project.AddAgentInstructions() {
				t.Fatal("unexpected instruction edit")
			}
			data, err := os.ReadFile(file)
			if err != nil || !strings.HasPrefix(string(data), tc.before) {
				t.Fatalf("original content changed: %q, %v", data, err)
			}
			extra := string(data[len(tc.before):])
			if !tc.add {
				if extra != "" {
					t.Fatalf("unexpected addition: %q", extra)
				}
				return
			}
			if strings.Contains(tc.before, "\r\n") {
				extra = strings.ReplaceAll(extra, "\r\n", "\n")
				if string(data[len(tc.before):]) != strings.ReplaceAll(extra, "\n", "\r\n") {
					t.Fatal("mixed line endings")
				}
			}
			if !strings.HasPrefix(strings.TrimSpace(extra), guidance) || strings.Count(extra, report) != 1 {
				t.Fatal(extra)
			}
		})
	}

	t.Run("symlink", func(t *testing.T) {
		root := t.TempDir()
		other := filepath.Join(t.TempDir(), "other.md")
		if err := os.WriteFile(other, []byte("Shared instructions."), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(other, filepath.Join(root, "AGENTS.md")); err != nil {
			t.Skip(err)
		}
		project, err := Start(root, "Booking desk", "")
		if err != nil || project.AddAgentInstructions() {
			t.Fatal("unexpected initialization result", err)
		}
		if data, err := os.ReadFile(other); err != nil || string(data) != "Shared instructions." {
			t.Fatalf("symlink target changed: %q, %v", data, err)
		}
	})
}
