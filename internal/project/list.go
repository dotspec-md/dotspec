package project

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/speccollection"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/dotspec-md/dotspec/internal/system"
)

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
// component's governing system or a subsystem's local parent.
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

// List presents the selected kind. System and component trees follow the
// same resolved Part of links as publication, even across sibling directories.
func List(dir string, d speckinds.Definition) ([]Entry, error) {
	if d.Layout.NamedSubject {
		return parts(dir, d)
	}
	members, err := speccollection.Members(dir, d.Layout, d.Plural, d.Heading)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, m := range members {
		entries = append(entries, entry(d.Layout, m.Name, m.Path, refer(m.System)))
	}
	return entries, nil
}

func parts(dir string, d speckinds.Definition) ([]Entry, error) {
	inspection := check.InspectSources(dir, d.Type)
	result := model.ExportInspection(inspection, speckinds.All())
	g := model.NewSpecification(result.Snapshot)
	parts := g.Selected(specfile.DocumentRootClass(d.Layout.Kind))
	// Listing needs readable declarations and valid parent links. A broken
	// citation elsewhere in a description belongs to check.
	if result.ExitCode != 0 {
		for _, finding := range result.Snapshot.MappingErrors(dir) {
			if result.ExitCode == 2 || len(parts) != len(inspection.Selected) ||
				finding.Rule == "relationship.part_of" || finding.Rule == "structure.part-of" {
				return nil, &finding
			}
		}
	}
	entries := []Entry{}
	for _, s := range parts {
		path := filepath.FromSlash(s.Source)
		parent, _ := g.Subject(s.Parent)
		item := entry(d.Layout, s.Name, path, nil)
		if s.Kind == "Component" {
			owner, ok := g.Subject(s.System)
			if !ok || parent.ID == "" {
				return nil, fmt.Errorf("cannot resolve Part of for %s", specfile.CallerPath(path))
			}
			item.PartOf = filepath.FromSlash(parent.Source)
			item.System = &SystemRef{owner.Name, filepath.FromSlash(owner.Source)}
		} else if parent.Selected {
			item.System = &SystemRef{parent.Name, filepath.FromSlash(parent.Source)}
		}
		entries = append(entries, item)
	}
	return entries, nil
}
