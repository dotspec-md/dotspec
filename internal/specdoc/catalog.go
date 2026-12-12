package specdoc

import (
	"bytes"
	"fmt"
	"maps"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Index declarations beside Markdown specifications. A catalog entry leads to
// the owning subject, where its native source and verification can be read together.
func (p *planner) indexSpecifications() {
	p.catalogReferences = map[string]model.Record{}
	for _, ref := range p.material.References {
		p.catalogReferences[id(ref)] = ref
		resolution := model.Object(ref["resolution"])
		if resolution["rule"] == "native-definition/1" && resolution["status"] == "resolved" {
			doc := p.sources[attr(ref, "source_document")]
			u, err := url.Parse(attr(ref, "authored_target"))
			if doc != nil && err == nil {
				target := path.Join(path.Dir(doc.path), u.Path)
				p.targets[sourceKey(target, u.Fragment)] = target + "#L" + strconv.Itoa(model.Number(resolution["line"]))
			}
		}
	}
	for _, s := range p.subjects {
		if s.name.level != 1 || s.kind() == "QualityModel" {
			continue
		}
		catalog := p.governing.index("Specifications")
		catalog.add(entry{title: s.name.title, target: s.file, note: s.collectionType()})
		ids := specfile.RenderedHeadingIDs{}
		ids.Next("Linked specifications")
		for _, declaration := range p.spec.GoverningSources(id(s.r)) {
			key := declaration.ID
			r := p.elements[key]
			title := attr(p.nodes[nameNode(r)], "decoded_text")
			anchor := attr(r, "anchor")
			dest := s.declarationFile() + "#" + ids.Next(title)
			p.targets[key] = dest
			p.targets[sourceKey(s.source.path, anchor)] = dest
			category := sentenceCase(strings.ReplaceAll(declaration.Defines, "-", " "))
			if s.declarations == nil {
				s.declarations = map[string][]model.Record{}
			}
			s.declarations[category] = append(s.declarations[category], r)

			member := entry{title: title, target: dest, note: s.name.title, linked: true}
			owner := s
			if !owner.isOverview() {
				owner = s.navigationParent
			}
			for ; owner != nil; owner = owner.navigationParent {
				collection := category
				if owner == p.governing && s.externalSystem {
					collection += " for other systems"
				}
				idx := owner.index(collection)
				idx.hasDeclarations = true
				if owner != s {
					idx.add(member)
				}
				if owner.kind() == "System" {
					break
				}
			}
			catalog.add(member)
		}
	}
	// A new project needs no directory that only leads back to itself.
	if idx := p.governing.indexes["Specifications"]; idx != nil && len(idx.members) == 1 && idx.members[0].target == p.governing.file {
		delete(p.governing.indexes, "Specifications")
	}
}

// Named native definitions resolve to their declaring line on code hosts.
func (p *planner) catalogLink(s *subject, r model.Record) string {
	return link(inlineText(attr(p.nodes[nameNode(r)], "decoded_text")), p.catalogDestination(s, r))
}

func (p *planner) catalogDestination(s *subject, r model.Record) string {
	ref := p.catalogReferences[attr(r, "source")]
	return p.documentLink(s.file, s.source.path, attr(ref, "authored_target"))
}

// The first layout pass identifies generated headings among authored headings.
// Only ordinary Markdown headings and links are published.
func (w *writer) catalogHeading(key, heading string) {
	if w.catalogHeadings == nil {
		w.catalogHeadings = map[int]string{}
	}
	w.catalogHeadings[w.out.Len()] = key
	fmt.Fprintln(&w.out, heading)
}

func (p *planner) indexCatalogFragments() {
	for _, s := range p.subjects {
		if !p.showsAssessment(s.r) && len(s.declarations) == 0 && !slices.ContainsFunc(s.overview, func(section overviewSection) bool {
			return section.directory != nil && section.directory.hasDeclarations
		}) {
			continue
		}
		w := p.renderSubject(s)
		body := []byte(w.out.String())
		doc := markdownParser.Parse(text.NewReader(body))
		ids := specfile.RenderedHeadingIDs{}
		ids.Next(s.name.title)
		s.catalogFragments = map[string]string{}
		_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if h, ok := n.(*ast.Heading); ok && entering {
				slug := ids.Next(specfile.RenderedText(h, body))
				if h.Lines().Len() == 0 {
					return ast.WalkContinue, nil
				}
				line := bytes.LastIndexByte(body[:h.Lines().At(0).Start], '\n') + 1
				if key, ok := w.catalogHeadings[line]; ok {
					s.catalogFragments[key] = slug

				}
			}
			return ast.WalkContinue, nil
		})
	}
}

// An authored section keeps its prose and children ahead of its declarations.
// Remaining categories get their own heading even if the source contains no prose.
func (p *planner) renderDetailCategories(w *writer, s *subject, headings []*heading) {
	pending := maps.Clone(s.declarations)
	start := 0
	for i, h := range headings {
		category := sentenceCase(strings.ToLower(h.title))
		if h.owner != s || h.level != s.name.level+1 || len(pending[category]) == 0 {
			continue
		}
		end := i + 1
		for end < len(headings) && headings[end].level > h.level {
			end++
		}
		p.renderPassage(w, s, headings[start:end], 0, false)
		p.renderLinked(w, s, category, nil, 3)
		delete(pending, category)
		start = end
	}
	p.renderPassage(w, s, headings[start:], 0, false)
	for _, category := range slices.Sorted(maps.Keys(pending)) {
		w.out.WriteByte('\n')
		w.catalogHeading("category."+specfile.NameSlug(category), "## "+category)
		p.renderLinked(w, s, category, nil, 3)
	}
}

// Every Linked list comes from declarations. Foreign entries lead to their
// owning report; local entries link to the governing source itself.
func (p *planner) renderLinked(w *writer, s *subject, category string, members []entry, level int) {
	_, linked := p.catalogMembers(s, category, members)
	if len(linked) == 0 {
		return
	}
	w.out.WriteByte('\n')
	w.catalogHeading("linked."+category, strings.Repeat("#", level)+" Linked")
	sortEntries(linked)
	w.out.WriteByte('\n')
	for _, e := range linked {
		dest := e.target
		if e.declaration == nil {
			dest = relative(w.file, e.target)
		}
		fmt.Fprintln(&w.out, "- "+link(inlineText(e.title), dest))
	}
}

func (p *planner) catalogMembers(s *subject, category string, members []entry) (ordinary, linked []entry) {
	for _, e := range members {
		if e.linked {
			e.note = ""
			linked = append(linked, e)
		} else {
			ordinary = append(ordinary, e)
		}
	}
	for _, r := range s.declarations[category] {
		linked = append(linked, entry{title: attr(p.nodes[nameNode(r)], "decoded_text"), target: p.catalogDestination(s, r), declaration: r})
	}
	return ordinary, linked
}

// The declaration index lives beside its owner's report so both pages can
// use the same relative source links. Its headings never depend on evidence.
func (s *subject) declarationFile() string {
	return strings.TrimSuffix(s.file, ".spec-report.md") + ".sources.md"
}

func (p *planner) renderDeclarationIndex(s *subject) {
	declarations := p.spec.GoverningSources(id(s.r))
	if len(declarations) == 0 {
		return
	}
	w := p.newPage(s.declarationFile(), Document{}, "Linked specifications")
	w.setBreadcrumb(s, nil)
	for _, declaration := range declarations {
		r := p.elements[declaration.ID]
		w.heading(p.catalogLink(s, r))
		category := sentenceCase(strings.ReplaceAll(declaration.Defines, "-", " "))
		w.text(w.link(s.name.title+" · "+category, s.file+"#"+s.catalogFragments["linked."+category]))
	}
	w.finish()
}
