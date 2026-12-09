package specdoc

import (
	"cmp"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func strategicRole(domain model.Record) string {
	if role := attr(domain, "strategic_role"); role != "" {
		return sentenceCase(role)
	}
	return "Unassessed"
}

// Each passage has one full-text home. Other subdomains it mentions link back
// there. Keep qualifications with the paragraph or list that introduces them.
type contributionBlock struct {
	part       *subject
	heading    *heading
	start, end int
	previews   map[string]string // excerpt around each domain link
	domains    []string
	home       string // local subdomain name node, or empty for the contributor's own section
	roleEdits  []replacement
}

func (p *planner) indexContributions() {
	p.contributors = map[string][]*contributionBlock{}
	refs := map[*subject][]model.Record{}
	for _, ref := range p.snapshot.References {
		if attr(ref, "role") != "contributes_to_subdomains" {
			continue
		}
		part := p.pages[attr(ref, "context_owner")]
		key := attr(model.Object(ref["resolution"]), "target")
		if part == nil || attr(p.elements[key], "kind") != "Subdomain" {
			continue
		}
		refs[part] = append(refs[part], ref)
	}
	for part, occurrences := range refs {
		p.indexSubjectContributions(part, occurrences)
	}
}

func (p *planner) indexSubjectContributions(part *subject, occurrences []model.Record) {
	slices.SortStableFunc(occurrences, func(a, b model.Record) int { return cmp.Compare(position(a, "start"), position(b, "start")) })
	part.subdomainLinks = map[string]string{}
	part.contributionBlocks = map[*heading][]*contributionBlock{}
	// Keep an authored block (including a list or quotation) intact when
	// its links describe one responsibility spanning several subdomains.
	nodes := model.Strings(model.Object(part.r["contributes_to_subdomains_content"])["content_nodes"])
	for _, ref := range occurrences {
		key := attr(model.Object(ref["resolution"]), "target")
		pos := position(ref, "start")
		h := part.source.headingAt(pos)
		if h == nil {
			continue
		}
		start, excerpt := p.contributionExcerpt(part, h, nodes, pos)
		blocks := part.contributionBlocks[h]
		if len(blocks) == 0 || blocks[len(blocks)-1].end <= start {
			// The first block takes any introduction; each later one
			// starts at the beginning of its Markdown block.
			if len(blocks) == 0 {
				start = h.end
			}
			blocks = append(blocks, &contributionBlock{part: part, heading: h, start: start, previews: map[string]string{}})
			part.contributionBlocks[h] = blocks
		}
		block := blocks[len(blocks)-1]
		block.end = position(ref, "end")
		domain := p.elements[key]
		if !slices.Contains(block.domains, key) {
			block.domains = append(block.domains, key)
			block.previews[nameNode(domain)] = excerpt
			p.contributors[nameNode(domain)] = append(p.contributors[nameNode(domain)], block)
		}
		if _, seen := part.subdomainLinks[key]; !seen {
			part.subdomainLinks[key] = attr(ref, "authored_target")
			if attr(domain, "owner") != id(part.r) {
				role := p.subdomainRole(domain, "")
				title := attr(p.nodes[nameNode(domain)], "decoded_text")
				label := contentText(part.source.passageMarkdown(pos, block.end))
				if !strings.EqualFold(title, label) {
					role = title + " · " + role
				}
				at := max(h.end, block.end)
				block.roleEdits = append(block.roleEdits, replacement{at, at, " *(" + inlineText(role) + ")*"})
			}
		}
	}
	for h, blocks := range part.contributionBlocks {
		for i, b := range blocks {
			b.end = h.bodyEnd
			if i+1 < len(blocks) {
				b.end = blocks[i+1].start
			}
			if !slices.ContainsFunc(b.domains, func(k string) bool { return attr(p.elements[k], "owner") != id(part.r) }) {
				b.home = nameNode(p.elements[b.domains[0]])
			}
		}
	}
}

// Move a whole Markdown block, but quote only the relevant paragraph when a
// contributor describes different responsibilities in adjacent list items.
func (p *planner) contributionExcerpt(part *subject, h *heading, nodes []string, pos int) (int, string) {
	for _, node := range nodes {
		block := p.nodes[node]
		start, end := position(block, "start"), position(block, "end")
		if start < h.end || pos < start || pos >= end {
			continue
		}
		excerpt := block
		for attr(excerpt, "node_kind") != "paragraph" {
			children := model.Strings(excerpt["children"])
			i := slices.IndexFunc(children, func(k string) bool {
				n := p.nodes[k]
				return position(n, "start") <= pos && pos < position(n, "end")
			})
			if i < 0 {
				break
			}
			child := p.nodes[children[i]]
			if attr(child, "node_kind") == "link" {
				break
			}
			excerpt = child
		}
		md := part.source.passageMarkdown(position(excerpt, "start"), position(excerpt, "end"))
		return start, indexPreview(contentText(md))
	}
	return h.end, indexPreview(contentText(sourceProse(part.source, h)))
}

func (p *planner) indexArchitectureContributions() {
	parts := map[string]*subject{}
	for _, s := range p.subjects {
		if len(s.subdomainLinks) > 0 {
			parts[s.file] = s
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
		role := p.subdomainRole(domain, perspective)
		domains = append(domains, entry{
			title:  attr(p.nodes[nameNode(domain)], "decoded_text"),
			target: p.documentLink(file, part.source.path, target),
			note:   role,
		})
	}
	sortEntries(domains)
	return domains
}

func (p *planner) subdomainRole(domain model.Record, perspective string) string {
	owner := attr(domain, "owner")
	role := strategicRole(domain)
	if owner != perspective {
		role += " for " + attr(p.nodes[nameNode(p.elements[owner])], "decoded_text")
	}
	return role
}

// Move local prose into the contributor list. Named subsections retain their
// own headings and anchors, including when they move below a declaration.
func (p *planner) placeLocalContributions(s *subject, groups map[string][][]*heading) {
	const field = "contributes_to_subdomains"
	if s.kind() != "System" || len(s.contributionBlocks) == 0 || len(groups["subdomains"]) == 0 {
		return
	}
	var remaining [][]*heading
	moved := map[string][]*heading{}
	s.foldedContributions = map[*heading]string{}
	for _, group := range groups[field] {
		root := group[0]
		keep := []*heading{root}
		homes := map[string]bool{}
		ownBody := s.contributionBlocks[root]
		previous := ""
		for _, h := range group {
			if blocks := s.contributionBlocks[h]; len(blocks) > 0 {
				previous = blocks[0].home
				break
			}
		}
		for _, b := range ownBody {
			previous = b.home
			homes[b.home] = true
		}
		for i := 1; i < len(group); {
			j := i + 1
			for j < len(group) && group[j].level > group[i].level {
				j++
			}
			subtree := group[i:j]
			home := s.contributionSubtreeHome(subtree, previous)
			homes[home] = true
			if home == "" {
				keep = append(keep, subtree...)
			} else {
				moved[home] = append(moved[home], subtree...)
				for _, h := range subtree {
					h.relocatedContribution = true
				}
			}
			previous = home
			i = j
		}
		if homes[""] || len(homes) == 0 {
			remaining = append(remaining, keep)
			continue
		}
		home := groups["subdomains"][0][0].node
		if len(homes) == 1 {
			for k := range homes {
				home = k
			}
		}
		if len(ownBody) == 0 && strings.TrimSpace(sourceProse(s.source, root)) != "" {
			// An introduction to separately titled contributions still belongs
			// with them. Keep it in the Subdomains introduction.
			intro := groups["subdomains"][0]
			groups["subdomains"][0] = slices.Insert(intro, 1, root)
			home = intro[0].node
		}
		s.foldedContributions[root] = home
	}
	groups[field] = remaining
	declarations := map[string]*heading{}
	for i, group := range groups["subdomains"] {
		var placed []*heading
		var domain string
		for _, h := range group {
			if h.subjectKind == "Subdomain" {
				placed = append(placed, moved[domain]...)
				domain = h.node
				declarations[domain] = h
			}
			placed = append(placed, h)
		}
		placed = append(placed, moved[domain]...)
		groups["subdomains"][i] = placed
	}
	// Headings inside a moved list or quotation still consume Markdown IDs at
	// their new position, before the following subdomain's anchor is allocated.
	for _, h := range s.source.headings {
		if len(h.bodyHeadings) == 0 || len(s.contributionBlocks[h]) == 0 {
			continue
		}
		h.bodyHeadings = slices.DeleteFunc(h.bodyHeadings, func(n model.Record) bool {
			pos := position(n, "start")
			for _, b := range s.contributionBlocks[h] {
				if dest := declarations[b.home]; dest != nil && pos >= b.start && pos < b.end {
					dest.bodyHeadings = append(dest.bodyHeadings, n)
					return true
				}
			}
			return false
		})
	}
}

// Keep a titled subtree intact. Mixed local/foreign prose stays with the
// contributor. Its local subdomains link back to the authored heading.
func (s *subject) contributionSubtreeHome(subtree []*heading, previous string) string {
	var homes []string
	for _, h := range subtree {
		for _, b := range s.contributionBlocks[h] {
			homes = append(homes, b.home)
			b.home = "" // render this passage under its own heading
		}
	}
	if len(homes) == 0 {
		return previous
	}
	if slices.Contains(homes, "") {
		return ""
	}
	return homes[0]
}

func (p *planner) renderContributors(w *writer, h *heading) {
	byPart := map[*subject][]*contributionBlock{}
	var parts []*subject
	for _, b := range p.contributors[h.node] {
		if _, ok := byPart[b.part]; !ok {
			parts = append(parts, b.part)
		}
		byPart[b.part] = append(byPart[b.part], b)
	}
	if len(parts) == 0 {
		return
	}
	slices.SortFunc(parts, func(a, b *subject) int {
		if a == b {
			return 0
		}
		if a == h.owner {
			return -1
		}
		if b == h.owner {
			return 1
		}
		return cmp.Or(strings.Compare(a.name.title, b.name.title), strings.Compare(a.file, b.file))
	})
	var lines []string
	for _, part := range parts {
		blocks := byPart[part]
		label := inlineText(part.name.title)
		first := blocks[0]
		if part != h.owner {
			lines = append(lines, "- "+w.link(label, p.targets[first.heading.node])+" — "+inlineText(first.previews[h.node]))
			continue
		}
		lines = append(lines, p.localContributor(w, h, blocks, label))
	}
	w.text("**Contributors**")
	w.text(strings.Join(lines, "\n"))
}

func (p *planner) localContributor(w *writer, h *heading, blocks []*contributionBlock, label string) string {
	var passages []string
	linked := map[string]bool{}
	for _, b := range blocks {
		dest := b.destinationNode()
		if dest != h.node && linked[dest] {
			continue
		}
		linked[dest] = true
		switch {
		case b.home == h.node:
			passages = append(passages, p.rebasedContribution(w, b, h))
		case b.home != "":
			// This passage explains several local domains; link to the
			// declaration that already carries the full explanation.
			passages = append(passages, "See "+w.link(inlineText(attr(p.nodes[b.home], "decoded_text")), p.targets[b.home])+" for the shared contribution.")
		default:
			passages = append(passages, "See "+w.link(inlineText(b.heading.title), p.targets[b.heading.node])+".")
		}
	}
	body := strings.Join(passages, "\n\n")
	separator := " — "
	if first := markdownParser.Parse(text.NewReader([]byte(body))).FirstChild(); first != nil && first.Kind() != ast.KindParagraph {
		separator = "\n\n  "
	}
	lines := strings.Split(body, "\n")
	for i := 1; i < len(lines); i++ {
		if lines[i] != "" {
			lines[i] = "  " + lines[i]
		}
	}
	return "- **" + label + "**" + separator + strings.Join(lines, "\n")
}

func (b *contributionBlock) destinationNode() string {
	return cmp.Or(b.home, b.heading.node)
}

func (p *planner) rebasedContribution(w *writer, b *contributionBlock, home *heading) string {
	omit := ""
	if home != nil {
		omit = relative(w.file, p.targets[home.node])
	}
	return p.rebaseLinks(w, b.part.source, b.start, b.end, omit, b.roleEdits...)
}

func (b *contributionBlock) markdown() string {
	return b.part.source.passageMarkdown(b.start, b.end, slices.Clone(b.roleEdits)...)
}

func (p *planner) requireContributors(page *Page, h *heading, anchor string) {
	seen := map[*subject]bool{}
	for _, b := range p.contributors[h.node] {
		if b.part != h.owner {
			if !seen[b.part] {
				requireSectionRoute(page, anchor, relative(h.owner.file, p.targets[b.heading.node]))
				page.RequiredSectionContent[anchor] = append(page.RequiredSectionContent[anchor], inlineText(b.previews[h.node]))
				seen[b.part] = true
			}
		} else if b.home != h.node {
			requireSectionRoute(page, anchor, relative(h.owner.file, p.targets[b.destinationNode()]))
		}
	}
}
