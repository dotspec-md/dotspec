package system

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeSpec(t *testing.T, dir, name string) string {
	t.Helper()
	path := Layout.Path(dir, strings.ToLower(name))
	writeFile(t, path, strings.Replace(validSpec, "# Parser", "# "+name, 1))
	return path
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func isolatedGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("Git is required for repository discovery tests")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInitNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	path, err := InitNamed(dir, "New system")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err != nil {
		t.Fatalf("template must be a valid system: %v", err)
	}
	writeFile(t, path, "existing user content")
	if _, err := InitNamed(dir, "New system"); err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("expected overwrite error, got %v", err)
	}
	contents, _ := os.ReadFile(path)
	if string(contents) != "existing user content" {
		t.Fatal("existing content changed")
	}
}

func TestGoverningSystemUsesNearestDeclaration(t *testing.T) {
	isolatedGit(t)
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	rootPath := writeSpec(t, dir, "Root")
	parser := filepath.Join(dir, "internal", "parser")
	parserPath := writeSpec(t, parser, "Parser")
	tokens := filepath.Join(parser, "tokens")
	if err := os.MkdirAll(tokens, 0o755); err != nil {
		t.Fatal(err)
	}
	spec, err := Governing(tokens)
	if err != nil || spec.Name != "Parser" {
		t.Fatalf("show: spec=%+v err=%v", spec, err)
	}
	// macOS temporary directories can have symlinked ancestors.
	wantParser, _ := filepath.EvalSymlinks(parserPath)
	wantRoot, _ := filepath.EvalSymlinks(rootPath)
	if spec.Path != wantParser {
		t.Fatalf("wrong source: %s", spec.Path)
	}
	spec, err = Governing(dir)
	if err != nil || spec.Name != "Root" || spec.Path != wantRoot {
		t.Fatalf("root show: spec=%+v err=%v", spec, err)
	}
}

func TestGoverningSystemHonorsRepositoryAndWorktreeBoundaries(t *testing.T) {
	isolatedGit(t)
	outer := t.TempDir()
	writeSpec(t, outer, "Outside")
	repo := filepath.Join(outer, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	git(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", "Initial")
	worktree := filepath.Join(outer, "worktree")
	git(t, repo, "worktree", "add", "--detach", worktree)
	for _, dir := range []string{repo, worktree} {
		if _, err := Governing(dir); err == nil || !strings.Contains(err.Error(), "no system spec") {
			t.Fatalf("lookup must stop at %s: %v", dir, err)
		}
		writeSpec(t, dir, "Inside")
		if spec, err := Governing(dir); err != nil || spec.Name != "Inside" {
			t.Fatalf("boundary show: spec=%+v err=%v", spec, err)
		}
	}
}

func TestGoverningSystemStopsAtNearestDeclaration(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "specs", "sample.system.spec.md"), "not a spec")
	child := filepath.Join(dir, "child")
	writeSpec(t, child, "Child")
	if target, err := Governing(child); err != nil || target.Name != "Child" {
		t.Fatal(target, err)
	}
	writeFile(t, filepath.Join(dir, "sibling/specs/store.component.spec.md"), "---\ntype: component-spec\n---\n# Store\n## Part of\n[Child](../../child/specs/child.system.spec.md)\n")
	if target, err := Governing(filepath.Join(dir, "sibling")); err != nil || target.Name != "Child" {
		t.Fatal(target, err)
	}
}

func discoveredSystems(dir string) ([]string, error) {
	dir, err := specfile.Directory(dir)
	if err != nil {
		return nil, err
	}
	files, err := specfile.Discover(dir, Layout.Match)
	for i, path := range files {
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return nil, err
		}
		files[i] = filepath.ToSlash(name)
	}
	return files, err
}

func TestSystemDiscoveryGitIgnoresAndSymlinks(t *testing.T) {
	isolatedGit(t)
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	writeSpec(t, dir, "Root")
	writeSpec(t, filepath.Join(dir, "tracked"), "Tracked")
	writeSpec(t, filepath.Join(dir, "deleted"), "Deleted")
	git(t, dir, "add", ".")
	if err := os.Remove(filepath.Join(dir, "deleted", "specs", "deleted.system.spec.md")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, ".gitignore"), "ignored/\ntracked/\nchoices/*\n!choices/keep/\n")
	writeFile(t, filepath.Join(dir, "ignored", "specs", "sample.system.spec.md"), "malformed but ignored")
	writeSpec(t, filepath.Join(dir, "choices", "keep"), "Kept")
	writeFile(t, filepath.Join(dir, "choices", "omit", "specs", "sample.system.spec.md"), "ignored")
	writeFile(t, filepath.Join(dir, "nested", ".gitignore"), "hidden/\n")
	writeFile(t, filepath.Join(dir, "nested", "hidden", "specs", "sample.system.spec.md"), "ignored")
	writeSpec(t, filepath.Join(dir, "nested", "visible"), "Visible")
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), "excluded/\n")
	writeFile(t, filepath.Join(dir, "excluded", "specs", "sample.system.spec.md"), "ignored")
	writeFile(t, filepath.Join(dir, ".git", "metadata", "specs", "sample.system.spec.md"), "not a spec")
	outside := t.TempDir()
	writeSpec(t, outside, "Outside")
	if err := os.Symlink(outside, filepath.Join(dir, "linked-directory")); err != nil {
		t.Fatal(err)
	}
	linkedFile := filepath.Join(dir, "linked-file")
	if err := os.MkdirAll(filepath.Join(linkedFile, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "specs", "outside.system.spec.md"), filepath.Join(linkedFile, "specs", "sample.system.spec.md")); err != nil {
		t.Fatal(err)
	}
	// A tracked directory replaced with a symlink must not expose outside files.
	writeSpec(t, filepath.Join(dir, "replaced"), "Replaced")
	git(t, dir, "add", "replaced")
	if err := os.RemoveAll(filepath.Join(dir, "replaced")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "replaced")); err != nil {
		t.Fatal(err)
	}
	nodes, err := discoveredSystems(dir)
	want := []string{"choices/keep/specs/kept.system.spec.md", "nested/visible/specs/visible.system.spec.md", "specs/root.system.spec.md", "tracked/specs/tracked.system.spec.md"}
	if err != nil || !reflect.DeepEqual(nodes, want) {
		t.Fatalf("got %v, %v; want %v", nodes, err, want)
	}
	nodes, err = discoveredSystems(filepath.Join(dir, "nested"))
	if err != nil || !reflect.DeepEqual(nodes, []string{"visible/specs/visible.system.spec.md"}) {
		t.Fatalf("scoped Git discovery: %v, %v", nodes, err)
	}
}

func TestSystemDiscoveryOutsideGitSkipsLinksAndNestedRepositories(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, dir, "Root")
	outside := t.TempDir()
	writeSpec(t, outside, "Outside")
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "nested", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeSpec(t, filepath.Join(dir, "nested"), "Nested repository")
	nodes, err := discoveredSystems(dir)
	if err != nil || !reflect.DeepEqual(nodes, []string{"specs/root.system.spec.md"}) {
		t.Fatalf("got %v, %v", nodes, err)
	}
}

func TestCommandsRejectInvalidPaths(t *testing.T) {
	dir := t.TempDir()
	file := writeSpec(t, dir, "Root")
	for _, path := range []string{filepath.Join(dir, "missing"), file} {
		if _, err := InitNamed(path, "New system"); err == nil {
			t.Fatal("init accepted invalid directory")
		}
		if _, err := Governing(path); err == nil {
			t.Fatal("lookup accepted invalid directory")
		}
	}
}
