package model

import (
	"cmp"
	"path/filepath"
	"slices"
)

// Specification indexes the decisions in one inspection or saved snapshot.
// Keep the source snapshot immutable for the lifetime of the view. Queries
// return values. Only Material shares the original source records.
type Specification struct {
	snapshot         *Snapshot
	resolver         *designResolver
	subjects         map[string]Subject
	graph            relationshipIndex
	assessments      map[assessmentKey]DomainAssessment
	responsibilities map[string][]Reference
	contracts        map[string][]string
}

// Subject distinguishes the declaring source and its owner from the system
// in whose specification it belongs. External means that the governing
// system and the declaration belong to different projects. A partial
// inspection can omit a local system without making it external.
type Subject struct {
	ID, Kind, Name, Source string
	Owner, System, Parent  string
	Selected, External     bool
}

func NewSpecification(s *Snapshot) *Specification {
	s = s.navigation()
	d := newDesignResolver(s)
	g := &Specification{snapshot: s, resolver: d, subjects: make(map[string]Subject, len(s.Elements))}
	for _, r := range s.Elements {
		source := d.index[String(r, "source_document")]
		id := String(r, "id")
		owner := String(r, "owner")
		if owner == "" {
			owner = String(r, "specification_owner")
		}
		system := governingSystem(r, d.index)
		target := d.index[String(d.index[system], "source_document")]
		g.subjects[id] = Subject{ID: id, Name: d.name(r), Kind: String(r, "kind"), Source: String(source, "locator"),
			Owner: owner, System: system, Parent: String(r, "part_of"), Selected: source["selected"] == true,
			External: system != "" && String(Object(source["project"]), "root") != String(Object(target["project"]), "root")}
	}
	g.indexRelationships()
	return g
}

// SourceMaterial exposes the original read-only passages and locations for
// faithful rendering. Semantic queries use the same acquisition.
type SourceMaterial struct {
	ProjectName                                                       string
	Documents, Sources, Elements, References, Fragments, ContentNodes []Record
}

func (g *Specification) Material() SourceMaterial {
	s := g.snapshot
	return SourceMaterial{ProjectName: String(Object(s.Scope["project"]), "name"), Documents: s.Documents, Sources: s.Sources, Elements: s.Elements, References: s.References, Fragments: s.Fragments, ContentNodes: s.ContentNodes}
}

func (g *Specification) Subject(id string) (Subject, bool) {
	s, ok := g.subjects[id]
	return s, ok
}

// Selected returns the declarations of a kind in source order. Acquiring
// a parent or reference as context does not add it to the result.
func (g *Specification) Selected(kind string) []Subject {
	var parts []Subject
	for _, part := range g.subjects {
		if part.Selected && part.Kind == kind {
			parts = append(parts, part)
		}
	}
	slices.SortFunc(parts, func(a, b Subject) int { return cmp.Or(cmp.Compare(a.Source, b.Source), cmp.Compare(a.ID, b.ID)) })
	return parts
}

// Root is the canonical directory resolved during acquisition. All relative
// publication and observation addresses must use this same directory.
func (g *Specification) Root() string {
	roots := Strings(g.snapshot.Scope["roots"])
	if len(roots) != 1 {
		return ""
	}
	return filepath.FromSlash(roots[0])
}

// WholeProject distinguishes an unknown subject from one outside a selection.
func (g *Specification) WholeProject() bool {
	return wholeProject(g.snapshot.Scope)
}

func wholeProject(scope Record) bool {
	roots := Strings(scope["roots"])
	project := String(Object(scope["project"]), "root")
	return len(roots) == 1 && (project == "" || roots[0] == project) && scope["inspection_complete"] == true &&
		len(Strings(scope["selected_spec_types"])) == len(compiledModel().catalog.Enums["SpecificationType"])
}

// Inside tests declared containment, including the boundary itself.
func (g *Specification) Inside(target, owner string) bool {
	seen := map[string]bool{}
	for target != "" && !seen[target] {
		if target == owner {
			return true
		}
		seen[target] = true
		target = g.subjects[target].Parent
	}
	return false
}
