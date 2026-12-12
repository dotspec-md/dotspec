package project

import (
	"encoding/json/jsontext"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

// Inspect checks a file with its context, a subtree, or the enclosing project.
// Only a full project comparison includes generated reports.
func Inspect(target string) (check.Report, error) {
	types := speckinds.All()
	if kind := check.MatchType(target, types); target != "" && kind != nil {
		dir, err := Working.Directory(filepath.Dir(target))
		if err != nil {
			return check.Report{}, err
		}
		return check.Focused(dir, filepath.Base(target), *kind, types...), nil
	}
	if info, err := os.Stat(target); target != "" && err == nil && !info.IsDir() {
		return check.Report{}, fmt.Errorf("unknown source document type: %s", target)
	}
	dir, err := Enclosing.Directory(target)
	if err != nil {
		return check.Report{}, err
	}
	return inspectProject(dir), nil
}

// InspectWorkspace delivers one complete report at a time so large workspaces
// do not have to retain every project's Markdown in memory.
func InspectWorkspace(dir string, visit func(specfile.Project, check.Report) error) (string, int, error) {
	w, err := specfile.FindWorkspace(dir)
	if err != nil {
		return "", 0, err
	}
	if len(w.Projects) == 0 {
		return "", 0, fmt.Errorf("no specification projects found in %s", specfile.CallerPath(w.Root))
	}
	code := 0
	for _, p := range w.Projects {
		report := inspectProject(p.Root)
		code = max(code, report.ExitCode())
		if err := visit(p, report); err != nil {
			return w.Root, code, err
		}
	}
	return w.Root, code, nil
}

// Complete projects share relationship resolution even when no report is
// requested. Focused checks and subtrees cannot establish project membership.
func inspectSources(path string) (check.Inventory, *model.Snapshot) {
	types := speckinds.All()
	inventory := check.InspectSources(path, types...)
	report := inventory.Report
	if !report.Scope.AtProjectRoot() || !report.Complete {
		return inventory, nil
	}
	exported := model.ExportInspection(inventory, types)
	if exported.ExitCode != 0 {
		report.Complete = exported.ExitCode != 2
		inventory.Report = report.WithFindings(exported.Snapshot.MappingErrors(report.Scope.Path)...)
	}
	return inventory, exported.Snapshot
}

// A reverse lookup scans the project that can contain incoming declarations.
// For shared files outside a project, use the project of the invoking directory.
func Inventory(operand string) (check.SourceReport, error) {
	if info, err := os.Lstat(operand); err == nil && info.Mode().IsRegular() {
		dir, err := specfile.Directory(filepath.Dir(operand))
		if err != nil {
			return check.SourceReport{}, err
		}
		file := filepath.Join(dir, filepath.Base(operand))
		project, err := specfile.FindProject(dir)
		if err != nil {
			return check.SourceReport{}, err
		}
		if project == nil {
			project, err = specfile.FindProject(".")
			if err != nil {
				return check.SourceReport{}, err
			}
		}
		if project != nil {
			dir = project.Root
		} else if repo, err := specfile.RepositoryRoot(dir); err != nil {
			return check.SourceReport{}, err
		} else if repo != "" {
			dir = repo
		}
		inventory, _ := inspectSources(dir)
		result := inventory.SourceReport()
		result.SelectedFile = file
		result.Files = slices.DeleteFunc(result.Files, func(f check.SourceFile) bool { return f.Path != file })
		return result, nil
	}
	dir, err := Enclosing.Directory(operand)
	if err != nil {
		return check.SourceReport{}, err
	}
	inventory, _ := inspectSources(dir)
	return inventory.SourceReport(), nil
}

// Export returns the validated interchange representation, so the CLI need
// only format the JSON. Source findings can accompany a valid snapshot.
func Export(operand string) (jsontext.Value, int, error) {
	path, err := Enclosing.Directory(operand)
	if err != nil {
		return nil, 0, err
	}
	result, err := model.Export(path, speckinds.All()...)
	if err != nil {
		return nil, 0, err
	}
	data, err := result.Snapshot.MarshalJSON()
	if err != nil {
		return nil, 0, err
	}
	findings, err := model.ValidateJSON(data)
	if err != nil {
		return nil, 0, fmt.Errorf("validate exported model: %w", err)
	}
	if len(findings) > 0 {
		return nil, 0, fmt.Errorf("exported model violates %d invariants; first: %s at %s: %s", len(findings), findings[0].Code, findings[0].Path, findings[0].Message)
	}
	return data, result.ExitCode, nil
}
