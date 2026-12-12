package main

import (
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Each report identifies its editable source. For a longer file, end the
// excerpt just before the named section, keeping the frontmatter intact.
var workedExamples = map[string]struct{ report, before string }{
	"system":            {"booking-desk/specification/systems/booking-desk/booking-desk.system.spec-report.md", ""},
	"domain":            {"todo/specification/systems/personal-task-list/domains/daily-planning.domain.spec-report.md", ""},
	"job":               {"todo/specification/systems/personal-task-list/jobs/decide-what-i-can-get-done-today.job.spec-report.md", "Steps"},
	"rule":              {"todo/specification/systems/personal-task-list/rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md", "Rationale"},
	"feature":           {"todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md", ""},
	"use-case":          {"todo/specification/systems/personal-task-list/use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md", "Extensions"},
	"requirement":       {"booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md", ""},
	"quality-attribute": {"todo/specification/systems/personal-task-list/quality/durability/durability.quality-attribute.spec-report.md", ""},
	"quality-model":     {"todo/specification/systems/personal-task-list/quality-models/personal-data-quality.quality-model-report.md", ""},
	"concept":           {"todo/specification/systems/personal-task-list/concepts/task.concept.spec-report.md", "Actions"},
	"component":         {"todo/specification/systems/personal-task-list/components/task-application/task-application.component.spec-report.md", "Interacts with"},
}

type workedExample struct {
	source, report, markdown string
	reportBody               []byte
}

func readExample(kind string) (workedExample, error) {
	selection, ok := workedExamples[kind]
	if !ok {
		return workedExample{}, fmt.Errorf("missing worked example for %s", kind)
	}
	e := workedExample{report: path.Join("examples", selection.report)}
	data, err := os.ReadFile(e.report)
	if err != nil {
		return e, err
	}
	report := specfile.NewMarkdown(data)
	e.reportBody = report.Body
	ref := report.Value("source")
	if ref == nil {
		return e, fmt.Errorf("missing source in %s", e.report)
	}
	file, _, _ := strings.Cut(ref.Value, "#")
	e.source = path.Join(path.Dir(e.report), file)
	data, err = os.ReadFile(e.source)
	if err != nil {
		return e, err
	}
	source := specfile.NewMarkdown(data)
	if typ := source.Value("type"); typ == nil || typ.Value != specfile.AuthoredType(kind) {
		return e, fmt.Errorf("expected a %s example in %s", kind, e.source)
	}
	e.markdown = string(source.Source)
	if selection.before != "" {
		var found bool
		e.markdown, _, found = strings.Cut(e.markdown, "\n## "+selection.before+"\n")
		if !found {
			return e, fmt.Errorf("missing section %q in %s", selection.before, e.source)
		}
	}
	return e, nil
}

func (e workedExample) code() string {
	return "```markdown " + path.Base(e.source) + " wrap\n" + strings.TrimSpace(e.markdown) + "\n```"
}

// The author writes the lead paragraph. Regenerate the rest of the example
// section without interpreting headings in the fenced source as guide sections.
func insertExample(page, kind, body string) (string, error) {
	e, err := readExample(kind)
	if err != nil {
		return "", err
	}
	outline, err := specfile.NewMarkdown([]byte(body)).Outline("guide")
	if err != nil {
		return "", err
	}
	for _, section := range outline.Sections {
		if section.Title != "Worked example" {
			continue
		}
		lead, _, _ := strings.Cut(outline.Body(section), "\n```markdown")
		source := "../../../" + e.source
		report := "../../../" + e.report
		links := fmt.Sprintf("[View complete source](%s) · [View generated report](%s)", source, report)
		return body[:section.ContentStart] + "\n" + strings.TrimSpace(lead) + "\n\n" + e.code() + "\n\n" + links + "\n\n" + body[section.End:], nil
	}
	return "", fmt.Errorf("missing Worked example heading in %s", page)
}

// Show the same Task search file as the Features guide alongside the linked
// report produced by dotspec build. Only the heading levels change for nesting.
func (s *webSite) homeExample() (generatedFile, error) {
	e, err := readExample("feature")
	if err != nil {
		return generatedFile{}, err
	}
	report, err := s.rewriteLinks(e.report, e.reportBody)
	if err != nil {
		return generatedFile{}, err
	}
	report = strings.ReplaceAll(report, "\n#", "\n###")
	body := fmt.Sprintf(`{/* Generated from %s%s

<Tabs sync={false}>
<Tab title="Markdown source">

%s

[View source on GitHub](%s)

</Tab>
<Tab title="Generated report">

%s

</Tab>
</Tabs>
`, e.source, generatedMarker, e.code(), githubSource+e.source, strings.TrimSpace(report))
	return generatedFile{"mintlify/snippets/feature-example.mdx", body}, nil
}
