package model

import (
	"path/filepath"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
)

func findingLocation(r Record, path string) diagnostic.Location {
	return diagnostic.Location{Path: path, Line: Number(r["line"]), Column: Number(r["column"]), Element: String(r, "element")}
}

// Source inspection findings have already been reported. If mapping fails,
// preserve its source path and position in the existing check report.
func (s *Snapshot) MappingErrors(root string) []diagnostic.Diagnostic {
	paths := make(map[string]string, len(s.Sources))
	for _, source := range s.Sources {
		paths[String(source, "id")] = String(source, "locator")
	}
	var findings []diagnostic.Diagnostic
	for _, r := range s.Diagnostics {
		if String(r, "severity") != "error" {
			continue
		}
		path := paths[String(r, "source")]
		if path == "" {
			path = root
		}
		var related []diagnostic.Location
		for _, loc := range records(r["related"]) {
			related = append(related, findingLocation(loc, filepath.FromSlash(String(loc, "locator"))))
		}
		findings = append(findings, *diagnostic.Error(String(r, "code"), String(r, "message"), findingLocation(r, filepath.FromSlash(path)), related...))
	}
	return findings
}
