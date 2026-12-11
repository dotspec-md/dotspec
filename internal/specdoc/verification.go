package specdoc

import (
	"fmt"
	"strings"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/verification"
)

func (p *planner) showsAssessment(record model.Record) bool {
	return len(p.assessment.Subjects[id(record)]) > 0
}

func (p *planner) renderVerification(w *writer, s *subject) {
	var rows []entry
	for _, declaration := range p.spec.GoverningSources(id(s.r)) {
		r := p.elements[declaration.ID]
		if p.showsAssessment(r) {
			rows = append(rows, entry{title: attr(p.nodes[nameNode(r)], "decoded_text"), declaration: r})
		}
	}
	if !p.showsAssessment(s.r) && len(rows) == 0 {
		return
	}
	w.out.WriteByte('\n')
	w.catalogHeading("verification", "## Verification")
	selection := p.assessment.Selection
	if selection.ProductRevision != "" {
		caption := "Selected revision " + inlineText(selection.ProductRevision) + " · " + inlineText(selection.Conditions)
		if selection.SpecificationRevision != "" {
			caption += " · specification " + inlineText(selection.SpecificationRevision)
		}
		w.text(caption)
	}
	var lines []string
	if p.showsAssessment(s.r) {
		lines = p.assessmentLines(s, s.r, "")
	}
	sortEntries(rows)
	for _, row := range rows {
		lines = append(lines, p.assessmentLines(s, row.declaration, p.catalogLink(s, row.declaration))...)
	}
	w.text(strings.Join(lines, "\n"))
}

func (p *planner) assessmentLines(s *subject, r model.Record, promise string) []string {
	checks := p.assessment.Subjects[id(r)]
	var lines []string
	indent := ""
	if promise != "" && len(checks) > 1 {
		lines = append(lines, "- "+promise)
		indent = "  "
	}
	for _, proc := range checks {
		var labels []string
		for _, key := range proc.DeclarationIDs {
			labels = append(labels, p.catalogLink(s, p.elements[key]))
		}
		label := strings.Join(labels, " / ")
		if label == "" {
			label = inlineText(proc.URI)
		}
		if promise != "" && len(checks) == 1 && label != promise {
			label = promise + " — " + label
		}
		lines = append(lines, indent+"- "+label)
		for _, obs := range proc.Observations {
			scope := "Other recorded observation"
			if obs.Matching {
				scope = "Matching observation"
			}
			dest := p.documentLink(s.file, verification.File, obs.Observation)
			line := fmt.Sprintf("%s  - %s · %s · %s · %s · %s", indent, scope, inlineText(obs.Outcome), inlineText(obs.ProductRevision), inlineText(obs.Conditions), link("Observation", dest))
			if obs.SpecificationRevision != "" {
				line += " · specification " + inlineText(obs.SpecificationRevision)
			}
			lines = append(lines, line)
		}
		if proc.Missing {
			lines = append(lines, indent+"  - No matching result for revision "+inlineText(p.assessment.Selection.ProductRevision)+".")
		}
	}
	return lines
}
