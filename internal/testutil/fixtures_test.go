package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSyntheticGitFixtures materializes synthetic source revisions as actual
// local Git repositories and verifies history and monorepo paths.
func TestSyntheticGitFixtures(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "repositories")
	gitRoot := t.TempDir()
	payments := filepath.Join(gitRoot, "payments-api")
	os.MkdirAll(payments, 0o755)
	git(t, payments, "init", "-q")
	git(t, payments, "config", "user.name", "F0 Fixture")
	git(t, payments, "config", "user.email", "f0@example.invalid")
	for _, revision := range []string{"v1.4.0", "v1.4.1"} {
		source := filepath.Join(root, "payments-api", revision)
		if err := copyFixtureTree(source, payments); err != nil {
			t.Fatal(err)
		}
		git(t, payments, "add", "-A")
		git(t, payments, "-c", "user.name=F0 Fixture", "-c", "user.email=f0@example.invalid", "commit", "-qm", revision)
		hash := gitOutput(t, payments, "rev-parse", "--short", "HEAD")
		git(t, payments, "tag", revision)
		t.Logf("payments-api %s=%s", revision, hash)
	}
	if got := strings.TrimSpace(gitOutput(t, payments, "rev-list", "--count", "HEAD")); got != "2" {
		t.Fatalf("expected two commits, got %s", got)
	}
	mono := filepath.Join(gitRoot, "platform-monorepo")
	os.MkdirAll(mono, 0o755)
	git(t, mono, "init", "-q")
	git(t, mono, "config", "user.name", "F0 Fixture")
	git(t, mono, "config", "user.email", "f0@example.invalid")
	if err := copyFixtureTree(filepath.Join(root, "platform-monorepo"), mono); err != nil {
		t.Fatal(err)
	}
	git(t, mono, "add", "-A")
	git(t, mono, "-c", "user.name=F0 Fixture", "-c", "user.email=f0@example.invalid", "commit", "-qm", "mono-2026-01")
	for _, path := range []string{"services/billing/handler.go", "services/ledger/writer.go"} {
		if _, err := os.Stat(filepath.Join(mono, filepath.FromSlash(path))); err != nil {
			t.Fatal(err)
		}
	}
	if strings.TrimSpace(gitOutput(t, mono, "rev-list", "--count", "HEAD")) != "1" {
		t.Fatal("expected one monorepo commit")
	}
}

func copyFixtureTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}
func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(output))
}
