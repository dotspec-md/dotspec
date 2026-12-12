package project

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/specdoc"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/verification"
)

// Publication has an entry point only after successful installation. Source
// errors leave the last edition in place and return the inspection findings.
type Publication struct {
	EntryPoint string
	Changes    specdoc.Changes
	Report     check.Report
}

func Publish(dir string) (Publication, error) {
	dir, err := specfile.Directory(dir)
	if err != nil {
		return Publication{}, err
	}
	p, err := find(dir)
	if err != nil {
		return Publication{}, err
	}
	if p == nil {
		return Publication{}, fmt.Errorf("no dotspec.yaml declares a project here; run dotspec init <system-name> to start one")
	}
	if !p.Build.Enabled {
		return Publication{}, fmt.Errorf("build.enabled is false in %s; remove that setting to build the generated specification", specfile.CallerPath(p.Manifest()))
	}
	plan, report := planPublication(p.Root)
	if plan == nil {
		return Publication{Report: report}, nil
	}
	changes, err := specdoc.Write(p.Root, plan)
	if err != nil {
		return Publication{}, err
	}
	report.GeneratedSpec = ""
	return Publication{EntryPoint: filepath.Join(p.Root, plan.EntryPoint), Changes: changes, Report: report}, nil
}

func inspectProject(path string) check.Report {
	plan, report := planPublication(path)
	if plan == nil {
		return report
	}
	findings, err := specdoc.Check(report.Scope.Path, plan)
	if err != nil {
		report.Complete = false
		report.GeneratedSpec = "incomplete"
		report = report.WithFindings(*diagnostic.Error("spec.inspect", err.Error(), diagnostic.Location{Path: report.Scope.Path}))
	} else {
		report.GeneratedSpec = "checked"
	}
	return report.WithFindings(findings...)
}

func planPublication(path string) (*specdoc.Plan, check.Report) {
	inventory, snapshot := inspectSources(path)
	report := inventory.Report
	if !report.Scope.AtProjectRoot() || !report.Scope.Project.Build.Enabled {
		return nil, report
	}
	report.GeneratedSpec = "blocked-by-source"
	if report.ExitCode() != 0 {
		return nil, report
	}
	plan, err := prepare(snapshot)
	if err != nil {
		var finding *diagnostic.Diagnostic
		if errors.As(err, &finding) {
			return nil, report.WithFindings(*finding)
		}
		return nil, report.WithFindings(*diagnostic.Error("spec.structure", err.Error(), diagnostic.Location{Path: report.Scope.Path}))
	}
	return plan, report
}

func prepare(snapshot *model.Snapshot) (*specdoc.Plan, error) {
	spec := model.NewSpecification(snapshot)
	root := spec.Root()
	evidence, err := verification.Read(root)
	if err != nil {
		return nil, err
	}
	assessment, err := verification.Assess(spec, evidence)
	if err != nil {
		return nil, err
	}
	return specdoc.Generate(spec, assessment)
}
