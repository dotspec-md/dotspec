package specdoc

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/mermaid"
	"github.com/dotspec-md/dotspec/internal/model"
)

// Each view opens one declared boundary. The file tree only determines where
// the reader can find a report, never which subjects belong inside the diagram.
type architectureView struct {
	owner                  *subject
	subsystems, components []*subject
	provided, required     []*subject
	partners               []string
}

func (p *planner) indexInterfaceContracts() {
	for _, part := range p.subjects {
		part.contractInterfaces = p.spec.ContractInterfaces(id(part.r))
	}
}

func (p *planner) architecture(owner *subject) architectureView {
	v := architectureView{owner: owner}
	boundary := p.spec.Boundary(id(owner.r))
	pages := func(ids []string) []*subject {
		var parts []*subject
		for _, target := range ids {
			if s := p.pages[target]; s != nil {
				parts = append(parts, s)
			}
		}
		return parts
	}
	v.subsystems = pages(boundary.Subsystems)
	v.components = pages(boundary.Components)
	// Structure follows source order. Interface lists retain declaration order.
	slices.SortFunc(v.subsystems, compareSubjects)
	slices.SortFunc(v.components, compareSubjects)
	v.provided = pages(boundary.Provided)
	v.required = pages(boundary.Required)
	for _, target := range boundary.Partners {
		if name := attr(p.nodes[nameNode(p.elements[target])], "decoded_text"); name != "" {
			v.partners = append(v.partners, name)
		}
	}
	return v
}

func (v architectureView) diagram(structure, boundary bool) string {
	var inside, outside strings.Builder
	nodes := make(map[string]int)
	node := 0
	add := func(parts []*subject, open, close string) {
		for _, s := range parts {
			node++
			nodes[id(s.r)] = node
			fmt.Fprintf(&inside, "        n%d%s\"%s\"%s\n", node, open, mermaid.Label(s.name.title), close)
		}
	}
	if structure {
		add(v.subsystems, "[[", "]]")
		add(v.components, "[", "]")
	}
	if boundary {
		add(v.provided, "([", "])")
		add(v.required, "([", "])")
		for _, name := range v.partners {
			node++
			fmt.Fprintf(&outside, "    owner ---|interacts with| n%d[\"%s\"]\n", node, mermaid.Label(name))
		}
	}
	if node == 0 {
		return ""
	}
	// Only draw edges with both endpoints visible at this level of the
	// decomposition. A mutual interaction needs one undirected edge.
	seen := make(map[[2]int]bool)
	connect := func(from, to int, label string) {
		pair := [2]int{min(from, to), max(from, to)}
		if from != 0 && to != 0 && from != to && !seen[pair] {
			fmt.Fprintf(&inside, "        n%d ---|%s| n%d\n", from, label, to)
			seen[pair] = true
		}
	}
	for _, group := range [][]*subject{v.subsystems, v.components} {
		for _, part := range group {
			from := nodes[id(part.r)]
			for _, target := range model.Strings(part.r["interacts_with"]) {
				connect(from, nodes[target], "interacts with")
			}
			for _, target := range part.contractInterfaces {
				connect(from, nodes[target], "contract")
			}
		}
	}
	label := mermaid.Label(v.owner.name.title)
	var diagram strings.Builder
	diagram.WriteString("\n```mermaid\nflowchart LR\n")
	if inside.Len() > 0 {
		fmt.Fprintf(&diagram, "    subgraph owner[\"%s\"]\n%s    end\n", label, inside.String())
	} else {
		fmt.Fprintf(&diagram, "    owner[\"%s\"]\n", label)
	}
	diagram.WriteString(outside.String())
	diagram.WriteString("```\n")
	return diagram.String()
}

func (v architectureView) sections() []overviewSection {
	sections := []overviewSection{
		{title: "Architecture", level: 2, sources: []string{"architecture"}, omitEmptyPassages: true},
		{title: "Part of", level: 3, sources: []string{"part_of"}, omitEmptyPassages: true},
	}
	hasParts := len(v.components)+len(v.subsystems) > 0
	kind := v.owner.kind()
	if hasParts && len(v.partners) > 0 {
		sections = append(sections,
			overviewSection{title: kind + " structure", level: 3, diagram: v.diagram(true, false)},
			overviewSection{title: kind + " context", level: 3, diagram: v.diagram(false, true)})
	} else if diagram := v.diagram(true, true); diagram != "" {
		// A caption keeps the diagram outside any preceding authored subsection.
		if v.owner.section("Part of") != nil || v.owner.section("Architecture") != nil {
			title := kind + " context"
			if hasParts {
				title = kind + " structure"
			}
			sections = append(sections, overviewSection{title: title, level: 3, diagram: diagram})
		} else {
			sections[0].diagram = diagram
		}
	}

	return append(sections,
		overviewSection{title: "Subsystems", collection: collectionTitle("System"), level: 3},
		overviewSection{title: "Components", collection: collectionTitle("Component"), level: 3},
		overviewSection{title: "Interfaces", collection: collectionTitle("Interface"), level: 3, sources: []string{"provided_interfaces", "required_interfaces"}},
		overviewSection{title: "Interactions", level: 3, sources: []string{"interacts_with"}, omitEmptyPassages: true},
	)
}
