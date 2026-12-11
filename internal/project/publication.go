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
	"github.com/dotspec-md/dotspec/internal/speckinds"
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
	plan, report := planPublication(p)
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
	dir, err := specfile.Directory(path)
	if err != nil {
		return check.Project(path, speckinds.All()...)
	}
	project, err := specfile.FindProject(dir)
	if err != nil || project == nil || !project.Build.Enabled || dir != project.Root {
		return check.Project(path, speckinds.All()...)
	}
	plan, report := planPublication(project)
	if plan == nil {
		return report
	}
	findings, err := specdoc.Check(dir, plan)
	if err != nil {
		report.Complete = false
		report.GeneratedSpec = "incomplete"
		report = report.WithFindings(*diagnostic.Error("spec.inspect", err.Error(), diagnostic.Location{Path: dir}))
	} else {
		report.GeneratedSpec = "checked"
	}
	return report.WithFindings(findings...)
}

func planPublication(project *specfile.Project) (*specdoc.Plan, check.Report) {
	root := project.Root
	inventory := check.InspectSources(root, speckinds.All()...)
	report := inventory.Report
	report.GeneratedSpec = "blocked-by-source"
	if report.ExitCode() != 0 {
		return nil, report
	}

	exported := model.ExportInspection(inventory)
	if exported.ExitCode != 0 {
		report.Complete = exported.ExitCode != 2
		return nil, report.WithFindings(exported.Snapshot.MappingErrors(root)...)
	}
	plan, err := prepare(exported.Snapshot)
	if err != nil {
		var finding *diagnostic.Diagnostic
		if errors.As(err, &finding) {
			return nil, report.WithFindings(*finding)
		}
		return nil, report.WithFindings(*diagnostic.Error("spec.structure", err.Error(), diagnostic.Location{Path: root}))
	}
	plan.InstructionFiles = project.Build.AgentInstructionFiles
	return plan, report
}

func prepare(snapshot *model.Snapshot) (*specdoc.Plan, error) {
	spec := model.NewSpecification(snapshot)
	root := spec.Root()
	evidence, err := verification.Read(root)
	if err != nil {
		return nil, err
	}
	assessment, err := verification.Assess(spec, root, evidence)
	if err != nil {
		return nil, err
	}
	return specdoc.Generate(snapshot, spec, assessment)
}
