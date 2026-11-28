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
	return a != nil && (len(a.Procedures) > 0 || len(a.Observations) > 0)
}

func (p *planner) renderVerification(w *writer, s *subject) {
	var rows []entry
	for _, key := range model.Strings(s.r["specifications"]) {
		r := p.elements[key]
		if p.showsAssessment(r) {
			rows = append(rows, entry{title: attr(p.nodes[nameNode(r)], "decoded_text"), declaration: r})
		}
	}
	if !p.showsAssessment(s.r) && len(rows) == 0 {
		return
	}
	w.out.WriteByte('\n')
	w.catalogHeading("verification", "## Verification")
	selection := p.evidence.Selection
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
	a := p.assessments[id(r)]
	var lines []string
	procedures := map[string]string{}
	for _, key := range model.Strings(r["verification"]) {
		proc := p.elements[key]
		uri := a.ProcedureSources[key]
		label := p.catalogLink(s, proc)
		if previous := procedures[uri]; previous != "" {
			label = previous + " / " + label
		}
		procedures[uri] = label
	}
	if a.UsedAsProcedure {
		uri := a.ProcedureSources[id(r)]
		if procedures[uri] == "" {
			procedures[uri] = p.catalogLink(s, r)
		}
	}
	ids := slices.Clone(a.Procedures)
	for _, obs := range a.Observations {
		if !slices.Contains(ids, obs.Procedure) {
			ids = append(ids, obs.Procedure)
		}
	}
	indent := ""
	if promise != "" && len(ids) > 1 {
		lines = append(lines, "- "+promise)
		indent = "  "
	}
	for _, proc := range ids {
		label := procedures[proc]
		if label == "" {
			label = inlineText(proc)
		}
		if promise != "" && len(ids) == 1 && label != promise {
			label = promise + " — " + label
		}
		lines = append(lines, indent+"- "+label)
		matched := false
		for _, obs := range a.Observations {
			if obs.Procedure != proc {
				continue
			}
			scope := "Other recorded observation"
			if p.evidence.Selection.Matches(obs.VerificationContext) && slices.Contains(a.Procedures, proc) {
				matched = true
				scope = "Matching observation"
			}
			dest := p.documentLink(s.file, model.VerificationFile, obs.Observation)
			line := fmt.Sprintf("%s  - %s · %s · %s · %s · %s", indent, scope, inlineText(obs.Outcome), inlineText(obs.ProductRevision), inlineText(obs.Conditions), link("Observation", dest))
			if obs.SpecificationRevision != "" {
				line += " · specification " + inlineText(obs.SpecificationRevision)
			}
			lines = append(lines, line)
		}
		if !matched && p.evidence.Selection.ProductRevision != "" && slices.Contains(a.Procedures, proc) {
			lines = append(lines, indent+"  - No matching result for revision "+inlineText(p.evidence.Selection.ProductRevision)+".")
		}
	}
	return lines
}
