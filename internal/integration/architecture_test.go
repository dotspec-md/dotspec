package integration_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Check production imports, including platform-specific files. Tests may
// exercise several components and are deliberately outside these rules.
func TestComponentBoundaries(t *testing.T) {
	const prefix = "github.com/dotspec-md/dotspec/internal/"
	forbidden := map[string][]string{
		"model":     {"verification", "specdoc", "guide", "speckinds"},
		"specdoc":   {"check", "speckinds", "guide"},
		"speckinds": {"model", "verification", "specdoc"},
		"cli":       {"specdoc", "verification"},
	}
	err := filepath.WalkDir("..", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		pkg := filepath.ToSlash(filepath.Dir(file))
		pkg = strings.TrimPrefix(pkg, "../")
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if pkg != "cli" && (path == "github.com/spf13/cobra" || path == "github.com/spf13/pflag" || strings.HasPrefix(path, "charm.land/")) {
				t.Errorf("%s imports command presentation %s", file, path)
			}
			dep, local := strings.CutPrefix(path, prefix)
			if !local {
				continue
			}
			if dep == "cli" || (dep == "project" && pkg != "cli") || slices.Contains(forbidden[pkg], dep) {
				t.Errorf("%s crosses the %s boundary by importing %s", file, pkg, dep)
			}
			if pkg == "check" && dep != "specfile" && dep != "diagnostic" {
				t.Errorf("%s imports %s instead of accepting a type integration", file, dep)
			}
			if pkg == "verification" && dep != "model" {
				t.Errorf("%s must assess only the declared model and observations", file)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
