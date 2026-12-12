package workspace

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"rex-jira/jira"
)

func TestWorktreeReuse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := filepath.Join(home, "example repo")
	git := func(dir string, args ...string) string {
		b, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(string(b), err)
		}
		return strings.TrimSpace(string(b))
	}
	git(home, "init", "-b", "main", repo)
	git(repo, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-m", "base")
	first, err := worktree(context.Background(), repo, "WEB-32")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(first, "local"), []byte("unfinished"), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := worktree(context.Background(), repo, "WEB-32")
	if err != nil || again != first || git(first, "branch", "--show-current") != "feature/WEB-32" || git(repo, "branch", "--show-current") != "main" {
		t.Fatal(again, err)
	}
	if _, err = os.Stat(filepath.Join(again, "local")); err != nil {
		t.Fatal(err)
	}
}
func TestPrompt(t *testing.T) {
	b, err := Prepare(jira.Issue{Key: "DEV-42", Summary: "test"}, jira.Detail{Description: jira.Node{Type: "text", Text: "Fix checkout\x1b[2J"}})
	if err != nil || !strings.Contains(b.Prompt, "Fix checkout") || strings.ContainsRune(b.Prompt, 27) {
		t.Fatal(err)
	}
	if _, err = Prepare(jira.Issue{Key: "../escape"}, jira.Detail{}); err == nil {
		t.Fatal("bad key")
	}
}
