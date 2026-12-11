package model

import "github.com/dotspec-md/dotspec/internal/diagnostic"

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
		findings = append(findings, *diagnostic.Error(String(r, "code"), String(r, "message"), diagnostic.Location{Path: path, Line: Number(r["line"]), Column: Number(r["column"]), Element: String(r, "element")}))
	}
	return findings
}
