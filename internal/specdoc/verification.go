package specdoc

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/model"
)

func (p *planner) readEvidence() error {
	evidence, err := model.ReadVerificationEvidence(p.root)
	if err != nil {
		return err
	}
	p.evidence = evidence
	p.assessments, err = p.snapshot.Assessments(p.root, p.evidence)
	return err
}

func (p *planner) showsAssessment(record model.Record) bool {
	a := p.assessments[id(record)]
	return a != nil && (len(a.Procedures) > 0 || len(a.Observations) > 0 || (record["criterion"] != nil && p.evidence.Selection.ProductRevision != ""))
}

func (p *planner) renderAssessment(w *writer, s *subject, record model.Record, heading string) {
	if !p.showsAssessment(record) {
		return
	}
	a := p.assessments[id(record)]
	w.text(heading)
	if len(a.Procedures) > 0 {
		for _, key := range model.Strings(record["verification"]) {
			w.text("- " + p.catalogLink(s, p.elements[key]))
		}
		if a.UsedAsProcedure {
			w.text("Procedure: " + p.catalogLink(s, record))
		}
	} else {
		w.text("No procedure linked.")
	}
	selection := p.evidence.Selection
	matched := false
	var observations []string
	for _, r := range a.Observations {
		current := selection.Matches(r.VerificationContext) && slices.Contains(a.Procedures, r.Procedure)
		matched = matched || current
		scope := "Other recorded observation"
		if current {
			scope = "Matching observation"
		}
		dest := p.documentLink(w.file, model.VerificationFile, r.Observation)

		line := fmt.Sprintf("- %s · %s · %s · %s · %s", scope, inlineText(r.Outcome), inlineText(r.ProductRevision), inlineText(strings.Join(strings.Fields(r.Conditions), " ")), link("Observation", dest))
		line += " · " + inlineText(r.Procedure)
		if r.SpecificationRevision != "" {
			line += " · specification " + inlineText(r.SpecificationRevision)
		}
		observations = append(observations, line)
	}
	if selection.ProductRevision != "" {
		caption := "Selected revision " + inlineText(selection.ProductRevision) + " · " + inlineText(strings.Join(strings.Fields(selection.Conditions), " "))
		if selection.SpecificationRevision != "" {
			caption += " · specification " + inlineText(selection.SpecificationRevision)
		}
		w.text(caption)
	}
	if !matched {
		w.text("No matching result recorded.")
	}
	w.text(strings.Join(observations, "\n"))
}

// Named headings provide individual declaration targets using plain Markdown.
// Their source link also lets a reader arriving from another report open the
// native definition, whether or not a procedure has been declared for it.
func (p *planner) renderVerification(w *writer, s *subject) {
	keys := model.Strings(s.r["specifications"])
	if len(keys) == 0 && !p.showsAssessment(s.r) {
		return
	}
	w.out.WriteByte('\n')
	w.catalogHeading("verification", "## Verification")
	p.renderAssessment(w, s, s.r, "")
	rows := make([]entry, 0, len(keys))
	for _, key := range keys {
		r := p.elements[key]
		rows = append(rows, entry{title: attr(p.nodes[nameNode(r)], "decoded_text"), declaration: r})
	}
	sortEntries(rows)
	for _, row := range rows {
		r := row.declaration
		w.out.WriteByte('\n')
		w.catalogHeading(attr(r, "anchor"), "### "+inlineText(row.title))
		w.text(link("Governing source", p.catalogDestination(s, r)))
		if p.showsAssessment(r) {
			p.renderAssessment(w, s, r, "")
		} else {
			w.text("No verification procedure declared.")
		}
	}
}
