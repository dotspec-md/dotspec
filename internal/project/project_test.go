package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotspec-md/dotspec/internal/qualitymodel/apply"
)

// The same edition must be planned by inspection and publication, including
// when the caller is working under a component.
func TestPublicationAndInspection(t *testing.T) {
	dir := t.TempDir()
	created, err := Start(dir, "Booking desk", "")
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "desk")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	first, err := Publish(sub)
	if err != nil || first.EntryPoint == "" || len(first.Changes.Written) == 0 {
		t.Fatal(first, err)
	}
	inspect := func(path, state string, code int) {
		t.Helper()
		report, err := Inspect(path)
		if err != nil || report.GeneratedSpec != state || report.ExitCode() != code {
			t.Fatalf("%s: %+v %v", path, report, err)
		}
	}
	inspect(dir, "checked", 0)
	inspect(sub, "out-of-scope", 0)
	inspect(created.System, "out-of-scope", 0)
	saved, err := os.ReadFile(first.EntryPoint)
	if err != nil {
		t.Fatal(err)
	}
	rewrite := func(file, content string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rewrite(first.EntryPoint, string(saved)+"\nAn unreviewed change.\n")
	inspect(dir, "checked", 1)
	fixed, err := Publish(dir)
	if err != nil || len(fixed.Changes.Written) != 1 {
		t.Fatal(fixed, err)
	}
	inspect(dir, "checked", 0)
	data, code, err := Export(dir)
	if err != nil || code != 0 || len(data) == 0 {
		t.Fatal(err, code)
	}
	rewrite(created.System, "broken")
	inspect(dir, "blocked-by-source", 1)
	blocked, err := Publish(sub)
	if err != nil || blocked.EntryPoint != "" || blocked.Report.ExitCode() != 1 {
		t.Fatal(blocked, err)
	}
	if got, err := os.ReadFile(first.EntryPoint); err != nil || string(got) != string(saved) {
		t.Fatal("last good publication changed", err)
	}
}

func TestAdoptionFromComponentDirectory(t *testing.T) {
	root := t.TempDir()
	created, err := Start(root, "Library", "")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "lending")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	preview, err := AdoptAttributes(dir, "", apply.Options{Attributes: []string{"speed"}, DryRun: true})
	if err != nil || preview.Target != created.System || len(preview.Entries) != 1 {
		t.Fatal(preview, created, err)
	}
	if _, err := os.Stat(preview.Entries[0].Path); !os.IsNotExist(err) {
		t.Fatal("preview wrote the attribute", err)
	}
	actual, err := AdoptAttributes(dir, "", apply.Options{Attributes: []string{"speed"}})
	if err != nil || len(actual.Entries) != 1 || actual.Entries[0].Path != preview.Entries[0].Path {
		t.Fatal(actual, err)
	}
	if _, err := os.Stat(actual.Entries[0].Path); err != nil {
		t.Fatal(err)
	}
}
