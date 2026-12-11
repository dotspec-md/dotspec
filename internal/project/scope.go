// Package project coordinates inspection, authoring and publication in a
// selected project. Callers own argument parsing and result presentation.
package project

import (
	"fmt"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Scope is where a command starts when no positional path narrows it. Each
// command declares its scope when it is built.
type Scope int

const (
	// Enclosing reads the enclosing project from its manifest root.
	Enclosing Scope = iota
	// Working creates files and looks up the nearest subject from the
	// working directory, which may lie inside a component.
	Working
)

// Directory resolves the directory a command reads or writes. A path narrows the
// scope and is relative to the working directory. Inspections report a path
// that cannot be read, so an unreadable path is returned unresolved.
func (s Scope) Directory(path string) (string, error) {
	narrowed := path != ""
	if !narrowed {
		path = "."
	}
	dir, err := specfile.Directory(path)
	if err != nil {
		if narrowed {
			return path, nil
		}
		return "", err
	}
	p, err := find(dir)
	if err != nil {
		return "", err
	}
	if p == nil || narrowed || s == Working {
		return dir, nil
	}
	return p.Root, nil
}

// A directory outside a project may still be a standalone source tree.
// Never silently choose a sibling project in a workspace.
func find(dir string) (*specfile.Project, error) {
	p, err := specfile.FindProject(dir)
	if err != nil || p != nil {
		return p, err
	}
	found, err := specfile.HasProjects(dir)
	if err != nil {
		return nil, err
	}
	if found {
		return nil, fmt.Errorf("%s is outside any specification project; run dotspec -C <project-dir>, or dotspec check --all", specfile.CallerPath(dir))
	}
	return nil, nil
}
