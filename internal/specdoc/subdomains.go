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
