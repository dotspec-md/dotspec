package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/dotspec-md/dotspec/internal/verification"
)

func productOf(t *testing.T, path string) *model.Specification {
	t.Helper()
	result, err := model.Export(path, speckinds.All()...)
	if err != nil || result.ExitCode != 0 {
		t.Fatal(err, result)
	}
	return model.NewSpecification(result.Snapshot)
}

func TestProductChangesAndVerificationObservations(t *testing.T) {
	projectFixture(t)
	const req = "specs/requirements/recover.requirement.spec.md"
	const protocol = "protocol.md"
	writeFixture(t, protocol, "# Protocol\n\n## Restart\nReopen the service and read the saved value.\n")
	writeFixture(t, "tests/restart.sh", "#!/bin/sh\nexit 0\n")
	writeFixture(t, "specs/quality/continuity/continuity.quality-attribute.spec.md", "---\ntype: quality-attribute-spec\n---\n# Continuity\n## Definition\nPreserve an acknowledged change.\n")
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	run := func(args ...string) string {
		t.Helper()
		code, out, errs := invoke(args...)
		if code != 0 {
			t.Fatalf("%v: %d %s %s", args, code, out, errs)
		}
		return out
	}
	members := func() map[string]string {
		t.Helper()
		g := productOf(t, ".")
		root, conflict := g.RootSystem()
		if conflict != nil || root == "" {
			t.Fatal(root, conflict)
		}
		selected := map[string]string{}
		for _, r := range g.Material().Elements {
			part, _ := g.Subject(model.String(r, "id"))
			if part.Selected && part.System == root && model.String(r, "owner") == "" {
				selected[part.Name] = part.Kind
			}
		}
		return selected
	}
	run("build")
	if text := read("specification/tool.system.spec-report.md"); !strings.Contains(text, "## Quality Attributes") || !strings.Contains(text, "Preserve an acknowledged change.") {
		t.Fatal(text)
	}
	const body = "---\ntype: requirement-spec\nquality_attributes: [continuity]\nverification:\n  - source: ../../tests/restart.sh\n    name: Restart script\n  - source: ../../protocol.md#restart\n    name: Manual restart protocol\n---\n# Recover\n\n## Statement\nRestore acknowledged work.\n\n## Criterion\nThe saved value survives restart.\n\n## Evidence\n[Citation](../../protocol.md#restart).\n"
	writeFixture(t, req, body)
	before := members()
	if !reflect.DeepEqual(before, map[string]string{"Recover": "Requirement", "Continuity": "SystemQualityAttribute", "Tool": "System"}) {
		t.Fatal(before)
	}
	if partial := productOf(t, "specs/requirements"); partial.WholeProject() {
		t.Fatal("subtree was treated as a complete project")
	}
	writeFixture(t, req, body+"\n## Adopts\n\n### Recovery protocol\n\n[Restart](../../protocol.md#restart).\n\n#### Edition\n\nevolving\n\n#### Applicability\n\nAfter acknowledged writes.\n")
	if adopted := members(); !reflect.DeepEqual(adopted, before) {
		t.Fatal(adopted)
	}
	run("build")
	const report = "specification/requirements/recover.requirement.spec-report.md"
	if text := read(report); !strings.Contains(text, "Manual restart protocol") || strings.Contains(text, "No matching result") || !strings.Contains(text, "After acknowledged writes.") {
		t.Fatal(text)
	}
	if !strings.Contains(read("specification/quality/continuity/continuity.quality-attribute.spec-report.md"), "recover.requirement.spec-report.md") {
		t.Fatal("classified requirement missing from attribute")
	}
	ctx := verification.Context{ProductRevision: "r2", Conditions: "local storage", SpecificationRevision: "v2"}
	evidence := verification.Evidence{Selection: ctx}
	for i, outcome := range []string{"fail", "pass", "fail", "pass", "inconclusive", "fail"} {
		result := verification.Result{Context: ctx, Subject: req, Procedure: "tests/restart.sh", Outcome: outcome, Observation: "https://example.test/observations/" + outcome}
		switch i {
		case 1:
			result.Procedure = protocol + "#restart"
		case 2:
			result.ProductRevision = "r1"
		case 3:
			result.Conditions = "other"
		case 4:
			result.SpecificationRevision = "v1"
		case 5:
			result.ProductRevision = ""
		}
		evidence.Results = append(evidence.Results, result)
	}
	data, err := json.Marshal(evidence)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "verification-results.json", string(data))
	run("build")
	text := read(report)
	if strings.Count(text, "Matching observation ·") != 2 || strings.Count(text, "Other recorded observation ·") != 4 || strings.Contains(text, "No matching result recorded.") {
		t.Fatal(text)
	}
	if observed := members(); !reflect.DeepEqual(before, observed) {
		t.Fatal("recording runs changed product membership")
	}
	run("check")
	writeFixture(t, "verification-results.json", `{"selection":{},"results":[]}`)
	if code, _, _ := invoke("build"); code == 0 || read(report) != text {
		t.Fatal("invalid evidence replaced the last valid report")
	}
}

func TestReferenceOnlyCatalog(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeFixture(t, "dotspec.yaml", "name: vocabulary\n")
	writeFixture(t, "specs/domains/planning.domain.spec.md", "---\ntype: domain-spec\n---\n# Planning\n\nDecide what to do next.\n")
	writeFixture(t, "specs/quality-models/team.quality-model.md", "---\ntype: quality-model\n---\n# Team\n## Quality attributes\n### Continuity\n**ID:** continuity\nKeep the record.\n")
	for _, args := range [][]string{{"build"}, {"check"}} {
		if code, out, errs := invoke(args...); code != 0 {
			t.Fatal(args, out, errs)
		}
	}
	if id, conflict := productOf(t, ".").RootSystem(); id != "" || conflict != nil {
		t.Fatal(id, conflict)
	}
	index, err := os.ReadFile("specification/vocabulary.project.spec-index.md")
	if err != nil || !strings.Contains(string(index), "[Quality models](<quality-models.md>)") || !strings.Contains(string(index), "[Domains](<domains.md>)") {
		t.Fatal(err, string(index))
	}
	page, err := os.ReadFile(filepath.Join(root, "specification", "quality-models.md"))
	if err != nil || !strings.Contains(string(page), "team.quality-model-report.md") {
		t.Fatal(err, string(page))
	}
}

func TestProductWithStructuralParentInAnotherProject(t *testing.T) {
	projectFixture(t)
	writeFixture(t, "specs/tool.system.spec.md", "---\ntype: system-spec\n---\n# Tool\n## Purpose\nAssist Demo.\n## Scope\nA local tool.\n## Part of\n[Demo](../apps/demo/specs/demo.system.spec.md).\n")
	for _, args := range [][]string{{"build"}, {"check"}} {
		if code, out, errs := invoke(args...); code != 0 {
			t.Fatal(args, out, errs)
		}
	}
	g := productOf(t, ".")
	id, conflict := g.RootSystem()
	local, _ := g.Subject(id)
	parent, _ := g.Subject(local.Parent)
	if conflict != nil || local.Name != "Tool" || parent.Name != "Demo" || parent.Selected {
		t.Fatal(local, parent, conflict)
	}
	report, err := os.ReadFile("specification/tool.system.spec-report.md")
	if err != nil || !strings.Contains(string(report), "### Part of") || !strings.Contains(string(report), "demo.system.spec.md") {
		t.Fatal(err, string(report))
	}
}

func TestLocallyAuthoredRequirementForExternalSystem(t *testing.T) {
	projectFixture(t)
	const entry = "specification/tool.system.spec-report.md"
	const local = "specification/requirements/remote.requirement.spec-report.md"
	const external = "specification/requirements-for-other-systems/remote.requirement.spec-report.md"
	check := func() {
		t.Helper()
		if code, out, errs := invoke("build"); code != 0 || !strings.Contains(out, "Built "+entry) {
			t.Fatal(code, out, errs)
		}
		if code, out, errs := invoke("check"); code != 0 {
			t.Fatal(code, out, errs)
		}
		if _, err := os.Stat("specification/tool.project.spec-index.md"); !os.IsNotExist(err) {
			t.Fatal("published an extra index", err)
		}
	}
	assertPage := func(path, text string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), text) {
			t.Fatal(path, err, string(data))
		}
	}
	writeFixture(t, "specs/requirements/local.requirement.spec.md", "---\ntype: requirement-spec\n---\n# Remote\n## Statement\nNotify a local operator.\n")
	check()
	assertPage(local, "Notify a local operator.")
	const remote = "specs/requirements/remote.requirement.spec.md"
	const declaration = "---\ntype: requirement-spec\n"
	const body = "---\n# Remote\n## Specification system\n[Demo](../../apps/demo/specs/demo.system.spec.md)\n## Statement\nNotify a remote operator.\n"
	writeFixture(t, remote, declaration+body)
	check()
	assertPage(entry, "[Requirements for other systems](<requirements-for-other-systems.md>)")
	assertPage("specification/requirements-for-other-systems.md", "(<requirements-for-other-systems/remote.requirement.spec-report.md>)")
	assertPage(external, "Notify a remote operator.")
	assertPage(local, "Notify a local operator.")
	writeFixture(t, "alerts.csv", "event,action\nerror,notify\n")
	writeFixture(t, remote, declaration+"specifications:\n  - {name: Alert rules, source: ../../alerts.csv, defines: requirements}\n"+body)
	check()
	assertPage(entry, "## Requirements for other systems")
	assertPage(entry, "requirements-for-other-systems/remote.requirement.sources.md#alert-rules")
	assertPage(external, "demo.system.spec.md")
	assertPage(local, "Notify a local operator.")
}

func TestProjectPublishingOnlyExternalRequirements(t *testing.T) {
	projectFixture(t)
	if err := os.Remove("specs/tool.system.spec.md"); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "specs/requirements/alert.requirement.spec.md", "---\ntype: requirement-spec\n---\n# Alert\n## Specification system\n[Demo](../../apps/demo/specs/demo.system.spec.md)\n## Statement\nNotify the operator.\n## Open questions\n- Which operator receives the first alert?\n")
	const entry = "specification/tool.project.spec-index.md"
	if code, out, errs := invoke("build"); code != 0 || !strings.Contains(out, "Built "+entry) {
		t.Fatal(code, out, errs)
	}
	if code, out, errs := invoke("check"); code != 0 {
		t.Fatal(code, out, errs)
	}
	for file, target := range map[string]string{
		entry: "requirements-for-other-systems.md",
		"specification/requirements-for-other-systems.md": "requirements-for-other-systems/alert.requirement.spec-report.md",
		"specification/open-questions.md":                 "requirements-for-other-systems/alert.requirement.spec-report.md#open-questions",
		"specification/specifications.md":                 "requirements-for-other-systems/alert.requirement.spec-report.md",
	} {
		if data, err := os.ReadFile(file); err != nil || !strings.Contains(string(data), target) {
			t.Errorf("%s: %v, %s", file, err, data)
		}
	}
	for _, file := range []string{"specification/systems", "specification/demo.system.spec-report.md", "apps/demo/specification"} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatal("published context", file, err)
		}
	}
}
