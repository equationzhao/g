//go:build !doc

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Equationzhao/g/internal/global"
)

func TestCLIOutputStyles(t *testing.T) {
	const subprocess = "G_TEST_OUTPUT_STYLES"
	if os.Getenv(subprocess) == "1" {
		argsStart := slices.Index(os.Args, "--")
		if argsStart < 0 {
			t.Fatal("missing subprocess argument separator")
		}
		os.Args = append([]string{"g"}, os.Args[argsStart+1:]...)
		main()
		return
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "README.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	run := func(t *testing.T, flags ...string) string {
		t.Helper()
		args := []string{"-test.run=^TestCLIOutputStyles$", "--", "--no-config", "--disable-index", "--no-icon", "--hyperlink=never", "-A"}
		args = append(args, flags...)
		args = append(args, dir)
		cmd := exec.CommandContext(t.Context(), executable, args...)
		cmd.Env = append(os.Environ(), subprocess+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("g %v: %v\n%s", flags, err, out)
		}
		return string(out)
	}

	t.Run("no color", func(t *testing.T) {
		want := []string{global.Underline + global.Bold + "README.md" + global.Reset, "a.txt"}
		for _, flag := range []string{"--no-color", "--color=never"} {
			lines := strings.FieldsFunc(run(t, "--byline", flag), func(r rune) bool {
				return r == '\n' || r == '\r'
			})
			slices.Sort(lines)
			if !slices.Equal(lines, want) {
				t.Errorf("g %s rendered %q, want %q", flag, lines, want)
			}
		}
	})
	t.Run("Markdown", func(t *testing.T) {
		for _, flags := range [][]string{{"--md", "--no-color"}, {"--format=md", "--color=always"}} {
			out := run(t, flags...)
			if strings.Contains(out, "\x1b") || !strings.Contains(out, "a.txt") || !strings.Contains(out, "README.md") {
				t.Errorf("g %v rendered %q, want Markdown without ANSI styles", flags, out)
			}
		}
	})
	t.Run("force color", func(t *testing.T) {
		out := run(t, "--byline", "--color=always")
		colorAndReset := regexp.MustCompile(`\x1b\[[0-9;]+ma\.txt` + regexp.QuoteMeta(global.Reset))
		if !colorAndReset.MatchString(out) {
			t.Errorf("g --color=always rendered %q, want color and reset around a.txt", out)
		}
	})
}
