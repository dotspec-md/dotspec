package specdoc

import (
	"cmp"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func strategicRole(assessment model.Record) string {
	if role := attr(assessment, "strategic_role"); role != "" {
		return sentenceCase(role)
	}
	return "Unassessed"
}

// Each passage has one full-text home. Other domains it mentions link back
// there. Keep qualifications with the paragraph or list that introduces them.
type contributionBlock struct {
	part       *subject
	heading    *heading
	start, end int
	previews   map[string]string // excerpt around each domain link
	domains    []string
	home       string // local domain name node, or empty for the contributor's own section
}

func (p *planner) indexContributions() {
	p.contributors = map[string][]*contributionBlock{}
	p.domainDescriptions = map[string]string{}
	sourceText := map[string]string{}
	for _, source := range p.snapshot.Sources {
		sourceText[id(source)] = attr(source, "markdown")
	}
	p.domainStrategy = map[string]map[string]model.Record{}
	for _, r := range p.snapshot.Elements {
		if attr(r, "kind") == "Domain" {
			for _, key := range model.Strings(model.Object(r["preamble"])["content_nodes"]) {
				n := p.nodes[key]
				if attr(n, "node_kind") == "paragraph" {
					md := sourceText[attr(r, "source_document")]
					start, end := position(n, "start"), position(n, "end")
					p.domainDescriptions[id(r)] = inlineText(paragraphPreview(md[start:end]))
					break
				}
			}
		}
		if attr(r, "kind") != "DomainAssessment" || attr(r, "assessed_domain") == "" {
			continue
		}
		system := attr(r, "owner")
		if p.domainStrategy[system] == nil {
			p.domainStrategy[system] = map[string]model.Record{}
		}
		p.domainStrategy[system][attr(r, "assessed_domain")] = r
	}
	refs := map[*subject][]model.Record{}
	for _, ref := range p.snapshot.References {
		if attr(ref, "role") != "domain_responsibilities" {
			continue
		}
		part := p.pages[attr(ref, "context_owner")]
		key := attr(model.Object(ref["resolution"]), "target")
		if part == nil || attr(p.elements[key], "kind") != "Domain" {
			continue
		}
		refs[part] = append(refs[part], ref)
	}
	for part, occurrences := range refs {
		p.indexSubjectContributions(part, occurrences)
	}
	for system, assessments := range p.domainStrategy {
		for domain, assessment := range assessments {
			key := nameNode(p.elements[domain])
			dest := nameNode(assessment)
			for _, b := range p.contributors[key] {
				if !p.withinSystem(b.part, system) {
					continue
				}
				b.previews[dest] = b.previews[key]
				p.contributors[dest] = append(p.contributors[dest], b)
			}
		}
	}
}

// Use structural membership only to scope a system report. The canonical
// domain lists every explicitly linked responsibility in the selected project.
func (p *planner) withinSystem(part *subject, system string) bool {
	for s := part; s != nil; s = s.navigationParent {
		if id(s.r) == system {
			return true
		}
	}
	return false
}

func (p *planner) indexSubjectContributions(part *subject, occurrences []model.Record) {
	slices.SortStableFunc(occurrences, func(a, b model.Record) int { return cmp.Compare(position(a, "start"), position(b, "start")) })
	part.domainLinks = map[string]string{}
	part.contributionBlocks = map[*heading][]*contributionBlock{}
	// Keep an authored block (including a list or quotation) intact when
	// its links describe one responsibility spanning several domains.
	nodes := model.Strings(model.Object(part.r["domain_responsibilities_content"])["content_nodes"])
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
		if _, seen := part.domainLinks[key]; !seen {
			part.domainLinks[key] = attr(ref, "authored_target")
		}
	}
	for h, blocks := range part.contributionBlocks {
		for i, b := range blocks {
			b.end = h.bodyEnd
			if i+1 < len(blocks) {
				b.end = blocks[i+1].start
			}
			if !slices.ContainsFunc(b.domains, func(k string) bool { return p.domainStrategy[id(part.r)][k] == nil }) {
				b.home = nameNode(p.domainStrategy[id(part.r)][b.domains[0]])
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
		if len(s.domainLinks) > 0 {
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
					member.contributions = p.domainEntries(owner.file, part, perspective)
				}
			}
		}
	}
}

// Use the authored target for links whose declaring system is outside the report.
func (p *planner) domainEntries(file string, part *subject, perspective string) []entry {
	var domains []entry
	for key, target := range part.domainLinks {
		domain := p.elements[key]
		role := strategicRole(p.domainStrategy[perspective][key])
		domains = append(domains, entry{
			title:  attr(p.nodes[nameNode(domain)], "decoded_text"),
			target: p.documentLink(file, part.source.path, target),
			note:   role,
		})
	}
	sortEntries(domains)
	return domains
}

// Move local prose into the contributor list. Named subsections retain their
// own headings and anchors, including when they move below a declaration.
func (p *planner) placeLocalContributions(s *subject, groups map[string][][]*heading) {
	const field = "domain_responsibilities"
	if s.kind() != "System" || len(s.contributionBlocks) == 0 || len(groups["domain_strategy"]) == 0 {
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
		home := groups["domain_strategy"][0][0].node
		if len(homes) == 1 {
			for k := range homes {
				home = k
			}
		}
		if len(ownBody) == 0 && strings.TrimSpace(sourceProse(s.source, root)) != "" {
			// An introduction to separately titled contributions still belongs
			// with them. Keep it in the Domains introduction.
			intro := groups["domain_strategy"][0]
			groups["domain_strategy"][0] = slices.Insert(intro, 1, root)
			home = intro[0].node
		}
		s.foldedContributions[root] = home
	}
	groups[field] = remaining
	declarations := map[string]*heading{}
	for i, group := range groups["domain_strategy"] {
		var placed []*heading
		var domain string
		for _, h := range group {
			if h.subjectKind == "DomainAssessment" {
				placed = append(placed, moved[domain]...)
				domain = h.node
				declarations[domain] = h
			}
			placed = append(placed, h)
		}
		placed = append(placed, moved[domain]...)
		groups["domain_strategy"][i] = placed
	}
	// Headings inside a moved list or quotation still consume Markdown IDs at
	// their new position, before the following domain's anchor is allocated.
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
// contributor. Its local domains link back to the authored heading.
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
			lines = append(lines, "- "+w.link(label, p.targets[first.destinationNode()])+" — "+inlineText(first.previews[h.node]))
			continue
		}
		lines = append(lines, p.localContributor(w, h, blocks, label))
	}
	w.text("**Systems and components**")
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
		omit = p.documentLink(w.file, b.part.source.path, b.part.domainLinks[home.assessedDomain])
	}
	return p.rebaseLinks(w, b.part.source, b.start, b.end, omit)
}

func (b *contributionBlock) markdown() string {
	return b.part.source.passageMarkdown(b.start, b.end)
}

func (p *planner) requireContributors(page *Page, h *heading, anchor string) {
	seen := map[*subject]bool{}
	for _, b := range p.contributors[h.node] {
		if b.part != h.owner {
			if !seen[b.part] {
				requireSectionRoute(page, anchor, relative(h.owner.file, p.targets[b.destinationNode()]))
				page.RequiredSectionContent[anchor] = append(page.RequiredSectionContent[anchor], inlineText(b.previews[h.node]))
				seen[b.part] = true
			}
		} else if b.home != h.node {
			requireSectionRoute(page, anchor, relative(h.owner.file, p.targets[b.destinationNode()]))
		}
	}
}
