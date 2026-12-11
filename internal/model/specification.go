package model

import "path/filepath"

// Specification indexes the decisions in one inspection or saved snapshot.
// Keep the source snapshot immutable for the lifetime of the view. Queries
// return values rather than exposing the index or the interchange records.
type Specification struct {
	snapshot *Snapshot
	resolver *designResolver
	subjects map[string]Subject
}

// Subject distinguishes the declaring source and its owner from the system
// in whose specification it belongs. A reference alone establishes neither.
type Subject struct {
	ID, Kind, Name, Source string
	Owner, System, Parent  string
	Selected               bool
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
		g.subjects[id] = Subject{ID: id, Name: d.name(r), Kind: String(r, "kind"), Source: String(source, "locator"),
			Owner: owner, System: String(r, "specification_system"), Parent: String(r, "part_of"), Selected: source["selected"] == true}
	}
	return g
}

func (g *Specification) Subject(id string) (Subject, bool) {
	s, ok := g.subjects[id]
	return s, ok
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
func (g *Specification) WholeProject(root string) bool {
	scope := g.snapshot.Scope
	roots := Strings(scope["roots"])
	return len(roots) == 1 && roots[0] == filepath.ToSlash(root) && scope["inspection_complete"] == true
}
