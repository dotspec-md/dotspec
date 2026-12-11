package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/system"
)

type Created struct {
	Name, Manifest, System string
	Enclosing              *specfile.Project
}

func Start(dir, title, name string) (Created, error) {
	if name == "" {
		name = specfile.NameSlug(title)
		if name != "" && !specfile.ValidProjectName(name) {
			return Created{}, fmt.Errorf("invalid project name %q derived from the system name; choose one with --name", name)
		}
	}
	// Inspect the enclosing manifest before creating either file.
	enclosing, err := specfile.EnclosingProject(dir)
	if err != nil {
		return Created{}, err
	}
	manifest, root, err := system.InitProject(dir, title, name)
	if err != nil {
		return Created{}, err
	}
	return Created{Name: name, Manifest: manifest, System: root, Enclosing: enclosing}, nil
}

// InstallExample publishes a copy in a fresh directory. On failure only
// the directory created for this attempt is removed.
func InstallExample(name string, sources fs.FS) (err error) {
	if err = os.Mkdir(name, 0755); err != nil {
		return fmt.Errorf("create example directory %s: %w", name, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(name))
		}
	}()
	if err = os.CopyFS(name, sources); err != nil {
		return err
	}

	result, err := Publish(name)
	if err != nil {
		return err
	}
	if result.EntryPoint == "" {
		return fmt.Errorf("cannot build example: %v", result.Report.Diagnostics)
	}
	return nil
}
