package model

import (
	"cmp"
	"path/filepath"
	"slices"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
)

// RootSystem identifies the publication root, or no system for a catalog.
// Only a complete selection can establish the project's root.
func (g *Specification) RootSystem() (string, *diagnostic.Diagnostic) {
	return g.resolver.localRoot(g.snapshot.Scope)
}

// Each system has at most one explicit parent and resolution has already
// rejected cycles. A unique local root therefore connects every selected
// system. A parent acquired only as context belongs to a different scope.
func (d *designResolver) localRoot(scope Record) (string, *diagnostic.Diagnostic) {
	if scope["project"] == nil || !wholeProject(scope) {
		return "", nil
	}
	var root string
	var locations []diagnostic.Location
	for _, r := range d.elements {
		if r["kind"] != "System" {
			continue
		}
		source := d.index[String(r, "source_document")]
		if source["selected"] != true {
			continue
		}
		parent := d.index[String(r, "part_of")]
		if parent == nil && r["part_of_content"] != nil {
			// An invalid parent link does not make this a second root.
			return "", nil
		}
		if d.index[String(parent, "source_document")]["selected"] == true {
			continue
		}
		root = String(r, "id")
		loc := diagnostic.Location{}
		if spans := records(Object(r["name"])["spans"]); len(spans) > 0 {
			loc = diagnostic.At([]byte(String(source, "markdown")), Number(spans[0]["start"]))
		}
		loc.Path = filepath.FromSlash(String(source, "locator"))
		locations = append(locations, loc)
	}
	if len(locations) < 2 {
		return root, nil
	}
	slices.SortFunc(locations, func(a, b diagnostic.Location) int {
		return cmp.Compare(filepath.ToSlash(a.Path), filepath.ToSlash(b.Path))
	})
	return "", diagnostic.Error("project.multiple-roots",
		"A project can have only one local root system. Link each subsystem to its parent under ## Part of, or give independent systems separate projects with their own dotspec.yaml files.",
		locations[0], locations[1:]...)
}
