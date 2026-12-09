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

// Bind only the listed part's own contributions. A subsystem's members have
// their own directory inside its report.
func (p *planner) indexPartContributions() {
	parts := map[string]*subject{}
	for _, ref := range p.snapshot.References {
		if attr(ref, "role") != "contributes_to_subdomains" {
			continue
		}
		part := p.pages[attr(ref, "context_owner")]
		key := attr(model.Object(ref["resolution"]), "target")
		if part == nil || attr(p.elements[key], "kind") != "Subdomain" {
			continue
		}
		if part.subdomainLinks == nil {
			part.subdomainLinks = map[string]string{}
			parts[part.file] = part
		}
		if _, ok := part.subdomainLinks[key]; !ok {
			part.subdomainLinks[key] = attr(ref, "authored_target")
		}
	}
	for _, owner := range p.subjects {
		perspective := attr(owner.r, "specification_system")
		if owner.kind() == "System" {
			perspective = id(owner.r)
		}
		for _, section := range owner.overview {
			if section.directory == nil || (section.title != "Components" && section.title != "Subsystems") {
				continue
			}
			for i := range section.directory.members {
				member := &section.directory.members[i]
				if part := parts[member.target]; part != nil {
					member.contributions = p.subdomainEntries(owner.file, part, perspective)
				}
			}
		}
	}
}

// Use the authored target for links whose declaring system is outside the report.
func (p *planner) subdomainEntries(file string, part *subject, perspective string) []entry {
	var domains []entry
	for key, target := range part.subdomainLinks {
		domain := p.elements[key]
		owner := attr(domain, "owner")
		role := strategicRole(domain)
		if owner != perspective {
			role += " for " + attr(p.nodes[nameNode(p.elements[owner])], "decoded_text")
		}
		domains = append(domains, entry{
			title:  attr(p.nodes[nameNode(domain)], "decoded_text"),
			target: p.documentLink(file, part.source.path, target),
			note:   role,
		})
	}
	sortEntries(domains)
	return domains
}

func (p *planner) renderSubdomainRoles(w *writer, s *subject) {
	domains := p.subdomainEntries(w.file, s, "")
	var lines []string
	for _, domain := range domains {
		w.requireLink(domain.target)
		lines = append(lines, "- "+link(inlineText(domain.title), domain.target)+" *("+inlineText(domain.note)+")*")
	}
	w.text(strings.Join(lines, "\n"))
}
