package speckinds

import (
	"path/filepath"
	"strings"

	"github.com/dotspec-md/dotspec/internal/speccollection"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/system"
)

// heading reads a specification's heading through its kind's reader.
func heading[T any](read func(string) (*T, error), name func(*T) string) func(string) (string, error) {
	return func(path string) (string, error) {
		spec, err := read(path)
		if err != nil {
			return "", err
		}
		return name(spec), nil
	}
}

// Entry is one specification in a list result. Paths are absolute.
type Entry struct {
	Kind   string     `json:"kind"`
	Slug   string     `json:"slug"`
	Name   string     `json:"name"`
	Path   string     `json:"path"`
	System *SystemRef `json:"system"`
	PartOf string     `json:"part_of,omitempty"`
}

// SystemRef names the system an entry belongs to: its associated system, a
// component's governing system or a system's enclosing system.
type SystemRef struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func refer(s *system.System) *SystemRef {
	if s == nil {
		return nil
	}
	return &SystemRef{s.Name, s.Path}
}

func entry(layout specfile.Layout, name, path string, owner *SystemRef) Entry {
	slug := strings.TrimSuffix(filepath.Base(path), layout.Suffix)
	if slug == filepath.Base(path) || "."+slug == layout.Suffix {
		slug = ""
	}
	return Entry{Kind: layout.Kind, Slug: slug, Name: name, Path: path, System: owner}
}

// Members lists this kind's files with their associated systems.
func (d Definition) Members(dir string) ([]Entry, error) {
	if d.tree != nil {
		return d.tree(dir)
	}
	members, err := speccollection.Members(dir, d.Layout, d.Plural, d.heading)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, m := range members {
		entries = append(entries, entry(d.Layout, m.Name, m.Path, refer(m.System)))
	}
	return entries, nil
}

func systemEntries(dir string) ([]Entry, error) {
	nodes, err := system.List(dir)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	var visit func([]*system.Node, *system.System)
	visit = func(nodes []*system.Node, parent *system.System) {
		for _, node := range nodes {
			entries = append(entries, entry(system.Layout, node.System.Name, node.System.Path, refer(parent)))
			visit(node.Children, node.System)
		}
	}
	visit(nodes, nil)
	return entries, nil
}

func componentEntries(dir string) ([]Entry, error) {
	members, err := system.Components(dir)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, m := range members {
		e := entry(system.ComponentLayout, m.Name, m.Path, refer(m.System))
		e.PartOf = m.Parent
		entries = append(entries, e)
	}
	return entries, nil
}
