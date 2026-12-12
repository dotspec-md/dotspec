package specdoc

import (
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark/util"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// addSourceContracts runs against the complete subject, heading, and collection
// inventory. A renderer that skips a body, membership list, or relationship
// cannot make that expectation disappear by omitting its formatting step.
func addSourceContracts(p *planner) error {
	for _, page := range p.plan.Pages {
		page.SectionDocs = map[string]Document{}
		page.declarationSections = map[string]string{}
		page.RequiredSectionContent = map[string][]string{}
	}
	for _, s := range p.subjects {
		page := p.plan.Pages[s.file]
		if page == nil {
			return fmt.Errorf("%s: no generated destination for %s", s.source.path, s.name.title)
		}
		page.Document = subjectDocument(s.file, s.source, s.name)
		page.Title = s.name.title
		requireRoute(page, page.Documents, "View source")
		page.RequiredContent = nil
		p.requireDeclarations(page, s)
		for _, section := range s.overview {
			if section.level == 2 {
				requireRoute(page, relativeURL(s.file, s.file, section.anchor), section.title)
			}
		}
		for _, h := range s.source.headings {
			if h.owner != s || h.inGlossary {
				continue
			}
			file, fragment, _ := strings.Cut(p.targets[h.node], "#")
			if h == h.detailEntry {
				requireRoute(page, relative(s.file, p.targets[h.node]), inlineText(h.title))
			}
			passagePage := p.plan.Pages[file]
			if passagePage == nil {
				return fmt.Errorf("%s: missing passage destination %s", s.source.path, file)
			}
			if fragment != "" {
				passagePage.RequiredAnchors = append(passagePage.RequiredAnchors, fragment)
				for _, r := range p.routes[h.node] {
					if r.label == "Referenced by" {
						requireSectionRoute(passagePage, fragment, relative(file, r.target))
					}
				}
				if h.subjectKind != "" {
					doc := subjectDocument(file, s.source, h)
					passagePage.SectionDocs[fragment] = doc
				}
			}
			if h.assessedDomain != "" {
				passagePage.RequiredSectionContent[fragment] = append(passagePage.RequiredSectionContent[fragment], p.domainDescriptions[h.assessedDomain])
			}
			if h.subjectKind == "DomainAssessment" || h.subjectKind == "Domain" {
				p.requireContributors(passagePage, h, fragment)
			}
			if blocks := s.contributionBlocks[h]; len(blocks) > 0 {
				for _, b := range blocks {
					home := fragment
					if b.home != "" {
						_, home, _ = strings.Cut(p.targets[b.home], "#")
					}
					passagePage.RequiredSectionContent[home] = append(passagePage.RequiredSectionContent[home], b.markdown())
					omit := ""
					if b.home != "" {
						omit = p.documentLink(file, s.source.path, s.domainLinks[b.domains[0]])
					}
					p.requirePassageLinks(passagePage, s.source, file, b.start, b.end, home, omit)
				}
				continue
			}
			p.requirePassageLinks(passagePage, s.source, file, h.end, h.bodyEnd, "", "")
			if h.end < h.bodyEnd {
				prose := sourceProse(s.source, h)

				if fragment != "" {
					passagePage.RequiredSectionContent[fragment] = append(passagePage.RequiredSectionContent[fragment], prose)
				}
			}
		}
		// Membership and section ownership are checked against the independent
		// source inventory above. Page sequence follows its reader-facing outline.
		for _, h := range readingOrder(s) {
			if h.owner != s {
				continue
			}
			file, _, _ := strings.Cut(p.targets[h.node], "#")
			destination := p.plan.Pages[file]
			if h.subjectKind == "DomainAssessment" {
				destination.RequiredContent = append(destination.RequiredContent, h.reportTitle())
			}
			if blocks := s.contributionBlocks[h]; len(blocks) > 0 {
				for _, b := range blocks {
					if b.home == "" {
						destination.RequiredContent = append(destination.RequiredContent, b.markdown())
					}
				}
			} else {
				destination.RequiredContent = append(destination.RequiredContent, sourceProse(s.source, h))
			}
			if h.subjectKind == "DomainAssessment" {
				for _, b := range p.contributors[h.node] {
					if b.home == h.node {
						destination.RequiredContent = append(destination.RequiredContent, b.markdown())
					}
				}
			}
		}
		for title, idx := range s.indexes {
			home, _, _ := strings.Cut(s.sectionIndex(title), "#")
			indexPage := p.plan.Pages[home]
			if indexPage == nil {
				return fmt.Errorf("%s: missing collection index %s", s.source.path, idx.file)
			}
			if s.browseCollection(title, idx) || title == "Quality models" {
				requireRoute(page, relative(s.file, idx.file), title)
			}
			anchor := specfile.NameSlug(title)
			if idx.overview == nil {
				requireRoute(indexPage, relative(home, s.file), s.name.title)
			} else {
				anchor = idx.overview.anchor
			}
			members := idx.members
			if idx.overview != nil && idx.hasDeclarations {
				var linked []entry
				members, linked = p.catalogMembers(s, title, members)
				linkedHeading := s.catalogFragments["linked."+title]
				indexPage.declarationSections[linkedHeading] = anchor
				requireDirectory(indexPage, home, linkedHeading, title, linked, true)
			}
			requireDirectory(indexPage, home, anchor, title, members, len(idx.passages) == 0 && (idx.overview == nil || (!idx.hasDeclarations && len(idx.overview.passages) == 0)))
			// Full passages on an index introduce their file at its first
			// contribution. Linked directory previews lead to subject reports.
			files := map[string]bool{}
			requireSource := func(anchor, dest, label string) {
				key := sourceFileKey(home, dest)
				if !files[key] {
					requireRoute(indexPage, dest, label)
					requireSectionRoute(indexPage, anchor, dest)
					files[key] = true
				}
			}
			for _, passage := range idx.passages {
				h := passage[0]
				_, anchor, _ := strings.Cut(p.targets[h.node], "#")
				requireSource(anchor, subjectDocument(home, s.source, h).Documents, "View section source")
			}
			if title == "Glossary" {
				for _, term := range s.glossary {
					for i, h := range term.headings {
						if h == term.topicsHeading {
							continue
						}
						anchor := term.anchors[i]
						if h.subjectKind != "" {
							indexPage.SectionDocs[anchor] = subjectDocument(idx.file, term.source, h)
						}
						edits := term.source.footnoteEdits(h.end, h.bodyEnd, term.notePrefix)
						body := sourceProse(term.source, h, edits...)
						if i == 0 {
							definition, ref := glossaryDefinition(body)
							indexPage.RequiredSectionContent[anchor] = []string{definition, ref}
						} else {
							indexPage.RequiredSectionContent[anchor] = []string{body}
						}
					}
					if term.topicsHeading != nil {
						anchor := term.anchors[0]
						topics := strings.Join(model.Strings(term.record["topics"]), ", ")
						indexPage.RequiredSectionContent[anchor] = append(indexPage.RequiredSectionContent[anchor], inlineText(topics))
					}
					dest := relativeURL(idx.file, term.source.path, term.headings[0].anchor)
					requireSource(term.anchors[0], dest, "Term source")
				}
			}

		}
		if s.kind() == "Feature" {
			requireDirectory(page, s.file, "", "Use cases", p.featureGoals(s), false)
		}
		if s != p.governing {
			parent := s.navigationParent
			if parent == nil {
				parent = s.system
			}
			requireRoute(page, relative(s.file, parent.file), parent.name.title)
		}
	}
	// Read typed relation facts independently of the renderer's choice to
	// present a relation inline, beside a section or in a related-items list.
	for a := range p.spec.Relationships() {
		projection := a.Projection
		rel, ok := reportRelation(projection)
		// Contributions are checked at the authored passage and at the domain.
		if !ok || rel.reverse.label == "Systems and components" {
			continue
		}
		left, right := a.Subject, a.Object
		for i, edge := range [][2]string{{left, right}, {right, left}} {
			from := p.ownerPage(p.elements[edge[0]])
			source, destination := p.targets[edge[0]], p.targets[edge[1]]
			if from == nil || source == "" || destination == "" || destination == source || p.nodes[nameNode(p.elements[edge[1]])] == nil {
				continue
			}
			file, fragment, _ := strings.Cut(source, "#")
			if destination == file {
				continue
			}
			if source == from.file {
				caption := rel.forward
				if i == 1 {
					caption = rel.reverse
				}
				if home := caption.directoryHome(from, destination); home != "" {
					file, fragment, _ = strings.Cut(home, "#")
				}
			}
			page := p.plan.Pages[file]
			dest := relative(file, destination)
			requireRoute(page, dest, "")
			if fragment != "" {
				requireSectionRoute(page, fragment, dest)
			}
		}
	}
	if p.governing.source == nil {
		entry := p.plan.Pages[p.governing.file]
		for title, idx := range p.governing.indexes {
			if idx.overview != nil {
				requireDirectory(entry, p.governing.file, idx.overview.anchor, title, idx.members, true)
				continue
			}
			requireRoute(entry, relative(p.governing.file, idx.file), title)
			requireDirectory(p.plan.Pages[idx.file], idx.file, specfile.NameSlug(title), title, idx.members, true)
		}
	}
	return nil
}

func (p *planner) requirePassageLinks(page *Page, sf *sourceFile, file string, start, end int, section, omit string) {
	for _, n := range sf.links {
		raw := attr(n, "destination")
		if raw == "" || position(n, "start") < start || position(n, "end") > end {
			continue
		}
		dest := p.documentLink(file, sf.path, raw)
		switch attr(n, "node_kind") {
		case "link":
			if dest == omit {
				continue
			}
			if section != "" {
				requireSectionRoute(page, section, dest)
			} else {
				requireRoute(page, dest, "")
			}
		case "image":
			page.RequiredResources = append(page.RequiredResources, dest)
		}
	}
}

// A directory row starts with the member's title link and can also link to its domains.
type directoryRow struct {
	title, destination, text string
	contributionTargets      []string // ordered destinations after the leading title link
	depth                    int      // nesting level within the directory list
}

type directoryContract struct {
	rows         []directoryRow
	wholeSection bool // the directory is the only content planned for this section
}

func requireDirectory(page *Page, file, anchor, title string, members []entry, wholeSection bool) {
	if len(members) == 0 {
		return
	}
	if page.DirectoryMembers == nil {
		page.DirectoryMembers = map[string]directoryContract{}
	}
	contract := directoryContract{wholeSection: wholeSection}
	entries := slices.Clone(members)
	sortEntries(entries)
	var add func([]entry, int)
	add = func(entries []entry, depth int) {
		for _, member := range entries {
			dest := member.target
			if member.declaration == nil {
				dest = relative(file, member.target)
			}
			row := directoryRow{title: member.title, destination: dest, text: member.title, depth: depth}
			if preview := directoryPreview(title, member.preview); preview != "" {
				row.text += " — " + preview
			}
			if member.note != "" {
				row.text += " (" + member.note + ")"
			}
			if len(member.children) > 0 && member.childLabel != "" {
				row.text += " " + member.childLabel
			}
			if len(member.contributions) > 0 {
				var domains []string
				for _, domain := range member.contributions {
					domains = append(domains, domain.title+" · "+domain.note)
					row.contributionTargets = append(row.contributionTargets, string(util.URLEscape([]byte(domain.target), true)))
				}
				row.text += " Domains: " + strings.Join(domains, ", ")
			}
			contract.rows = append(contract.rows, row)
			requireRoute(page, dest, inlineText(member.title))
			add(member.children, depth+1)
		}
	}
	add(entries, 0)
	page.DirectoryMembers[anchor] = contract
}

func requireSectionRoute(page *Page, fragment, dest string) {
	if page.RequiredSectionLinks == nil {
		page.RequiredSectionLinks = map[string][]string{}
	}
	if !slices.Contains(page.RequiredSectionLinks[fragment], dest) {
		page.RequiredSectionLinks[fragment] = append(page.RequiredSectionLinks[fragment], dest)
	}
}

func requireRoute(page *Page, dest, label string) {
	if !slices.Contains(page.RequiredLinks, dest) {
		page.RequiredLinks = append(page.RequiredLinks, dest)
	}
	if label == "" {
		return
	}
	if page.RequiredLabels == nil {
		page.RequiredLabels = map[string][]string{}
	}
	if !slices.Contains(page.RequiredLabels[dest], label) {
		page.RequiredLabels[dest] = append(page.RequiredLabels[dest], label)
	}
}

// documentLink preserves external references and resolves an authored relative
// URL through the canonical target map before rebasing it for a generated page.
func (p *planner) documentLink(pagePath, sourcePath, raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "/") {
		return raw
	}
	target := sourcePath
	if u.Path != "" {
		target = path.Join(path.Dir(sourcePath), u.Path)
	}
	dest := relativeURL(pagePath, target, u.Fragment)
	key := sourceKey(target, u.Fragment)
	canonical := p.glossaryTargets[pagePath][key]
	if canonical == "" {
		canonical = p.targets[key]
	}
	if canonical != "" {
		dest = relative(pagePath, canonical)
	}
	if u.RawQuery != "" || u.ForceQuery {
		out, err := url.Parse(dest)
		if err == nil {
			out.RawQuery = u.RawQuery
			out.ForceQuery = u.ForceQuery
			return out.String()
		}
	}
	return dest
}

// Derive native routes from the source records independently of the rendered
// headings. A working link on another page or in another category cannot
// satisfy the declaring subject's contract.
func (p *planner) requireDeclarations(page *Page, s *subject) {
	for category, records := range s.declarations {
		linked := s.catalogFragments["linked."+category]
		if !s.isOverview() {
			section := s.catalogFragments["category."+specfile.NameSlug(category)]
			for _, h := range readingOrder(s) {
				if h.owner == s && h.level == s.name.level+1 && strings.EqualFold(h.title, category) {
					_, section, _ = strings.Cut(p.targets[h.node], "#")
					break
				}
			}
			page.declarationSections[linked] = section
			_, entries := p.catalogMembers(s, category, nil)
			requireDirectory(page, s.file, linked, category, entries, true)
		}
		for _, r := range records {
			destPage, anchor, _ := strings.Cut(p.targets[id(r)], "#")
			target := p.plan.Pages[destPage]
			dest := p.catalogDestination(s, r)
			requireSectionRoute(target, anchor, dest)
			for _, proc := range p.spec.Procedures(id(r)) {
				requireSectionRoute(page, s.catalogFragments["verification"], p.catalogDestination(s, p.elements[proc.ID]))
			}
		}
	}
}
