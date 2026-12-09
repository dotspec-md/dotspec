package specdoc

import (
	"strings"

	"github.com/dotspec-md/dotspec/internal/model"
)

func strategicRole(domain model.Record) string {
	if role := attr(domain, "strategic_role"); role != "" {
		return sentenceCase(role)
	}
	return "Unassessed"
}

func (p *planner) renderSubdomains(w *writer, s *subject) {
	var domains []entry
	for _, key := range model.Strings(s.r["subdomains"]) {
		domain := p.elements[key]
		row := entry{title: attr(p.nodes[nameNode(domain)], "decoded_text"), target: p.targets[key], note: strategicRole(domain)}
		nodes := model.Strings(model.Object(domain["strategic_rationale"])["content_nodes"])
		if len(nodes) > 0 {
			raw := s.source.data[position(p.nodes[nodes[0]], "start"):position(p.nodes[nodes[len(nodes)-1]], "end")]
			row.preview = indexPreview(contentText(raw))
		}
		for _, route := range p.routes[nameNode(domain)] {
			if route.label == "Contributors" {
				row.children = append(row.children, entry{title: route.title, target: route.target})
			}
		}
		domains = append(domains, row)
	}
	sortEntries(domains)
	lines := []string{"| Subdomain | Strategic role | Why it matters here | Contributors |", "| --- | --- | --- | --- |"}
	for _, row := range domains {
		var contributors []string
		for _, contributor := range row.children {
			contributors = append(contributors, w.link(inlineText(contributor.title), contributor.target))
		}
		lines = append(lines, "| "+w.link(inlineText(row.title), row.target)+" | "+row.note+" | "+inlineText(row.preview)+" | "+strings.Join(contributors, ", ")+" |")
	}
	w.text(strings.Join(lines, "\n"))
}

// Use the authored link to retain its source destination when its declaring
// system is outside this report. Multiple citations still introduce one role.
func (p *planner) renderSubdomainRoles(w *writer, s *subject) {
	var domains []entry
	seen := map[string]bool{}
	for _, ref := range p.snapshot.References {
		if attr(ref, "context_owner") != id(s.r) || attr(ref, "role") != "contributes_to_subdomains" {
			continue
		}
		key := attr(model.Object(ref["resolution"]), "target")
		domain := p.elements[key]
		if attr(domain, "kind") != "Subdomain" || seen[key] {
			continue
		}
		seen[key] = true
		owner := p.elements[attr(domain, "owner")]
		domains = append(domains, entry{
			title:  attr(p.nodes[nameNode(domain)], "decoded_text"),
			target: p.documentLink(w.file, s.source.path, attr(ref, "authored_target")),
			note:   strategicRole(domain) + " for " + attr(p.nodes[nameNode(owner)], "decoded_text"),
		})
	}
	sortEntries(domains)
	var lines []string
	for _, domain := range domains {
		w.requireLink(domain.target)
		lines = append(lines, "- "+link(inlineText(domain.title), domain.target)+" *("+inlineText(domain.note)+")*")
	}
	w.text(strings.Join(lines, "\n"))
}
