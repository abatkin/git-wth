package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCliConfigAndConfigRegexp(t *testing.T) {
	dir := newGitRepo(t)
	chdir(t, dir)

	runGit(t, dir, "config", "wth.test", "value")
	runGit(t, dir, "config", "remote.origin.url", "https://example.invalid/repo.git")

	cli := Cli{}
	got, err := cli.Config("wth.test")
	if err != nil {
		t.Fatalf("Config returned error: %v", err)
	}
	if got != "value" {
		t.Fatalf("Config = %q, want value", got)
	}

	lines, err := cli.ConfigRegexp(`^remote\..*\.url`)
	if err != nil {
		t.Fatalf("ConfigRegexp returned error: %v", err)
	}
	if got, want := lines, []string{"remote.origin.url https://example.invalid/repo.git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ConfigRegexp = %v, want %v", got, want)
	}
}

func TestCliLogShowRefAndSymbolicRefHead(t *testing.T) {
	dir := newGitRepo(t)
	chdir(t, dir)
	writeRepoFile(t, dir, "README.md", "one\n")
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-m", "initial commit")

	cli := Cli{}
	logs, err := cli.Log("%s", "HEAD")
	if err != nil {
		t.Fatalf("Log returned error: %v", err)
	}
	if got, want := logs, []string{"initial commit"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Log = %v, want %v", got, want)
	}

	refs, err := cli.ShowRef()
	if err != nil {
		t.Fatalf("ShowRef returned error: %v", err)
	}
	if len(refs) != 1 || refs[0].Name != "heads/main" || refs[0].SHA == "" {
		t.Fatalf("ShowRef = %#v, want one heads/main ref", refs)
	}

	head, err := cli.SymbolicRefHead()
	if err != nil {
		t.Fatalf("SymbolicRefHead returned error: %v", err)
	}
	if head != "heads/main" {
		t.Fatalf("SymbolicRefHead = %q, want heads/main", head)
	}
}

func TestCliShowRefNoRefs(t *testing.T) {
	dir := newGitRepo(t)
	chdir(t, dir)

	refs, err := (Cli{}).ShowRef()
	if err != nil {
		t.Fatalf("ShowRef returned error: %v", err)
	}
	if refs != nil {
		t.Fatalf("ShowRef = %#v, want nil refs", refs)
	}
}

func TestCliModifiedAndStagedChanges(t *testing.T) {
	dir := newGitRepo(t)
	chdir(t, dir)
	writeRepoFile(t, dir, "tracked.txt", "one\n")
	runGit(t, dir, "add", "tracked.txt")
	runGit(t, dir, "commit", "-m", "track file")

	cli := Cli{}
	modified, err := cli.HasModifiedFiles()
	if err != nil {
		t.Fatalf("HasModifiedFiles returned error: %v", err)
	}
	if modified {
		t.Fatal("HasModifiedFiles = true, want false before edit")
	}
	staged, err := cli.HasStagedChanges()
	if err != nil {
		t.Fatalf("HasStagedChanges returned error: %v", err)
	}
	if staged {
		t.Fatal("HasStagedChanges = true, want false before staging")
	}

	writeRepoFile(t, dir, "tracked.txt", "two\n")
	modified, err = cli.HasModifiedFiles()
	if err != nil {
		t.Fatalf("HasModifiedFiles returned error after edit: %v", err)
	}
	if !modified {
		t.Fatal("HasModifiedFiles = false, want true after edit")
	}

	runGit(t, dir, "add", "tracked.txt")
	staged, err = cli.HasStagedChanges()
	if err != nil {
		t.Fatalf("HasStagedChanges returned error after add: %v", err)
	}
	if !staged {
		t.Fatal("HasStagedChanges = false, want true after add")
	}
}

func newGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git executable not available")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test User")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s returned error: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%q) returned error: %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
}

func writeRepoFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}
