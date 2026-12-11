package model

import "slices"

// Enclosing returns the architectural parent or the owner in the selected
// specification system. Subject.Owner still identifies a different local
// owner when the author explicitly selected a system elsewhere.
func (g *Specification) Enclosing(id string) string {
	s := g.subjects[id]
	switch s.Kind {
	case "System":
		return s.Parent
	case "Component":
		if p := g.subjects[s.Parent]; p.ID == s.System || p.System == s.System {
			return s.Parent
		}
	default:
		if o := g.subjects[s.Owner]; s.System == "" || o.ID == s.System || o.System == s.System {
			return s.Owner
		}
	}
	return s.System
}

// ObligationScopes includes both ownership and explicit applicability.
// A separately specified subsystem ends each chain, even when its parent
// belongs to the same product.
func (g *Specification) ObligationScopes(id string) []string {
	switch g.subjects[id].Kind {
	case "Requirement", "Rule":
	default:
		return nil
	}
	var scopes []string
	add := func(part string) {
		for part != "" && !slices.Contains(scopes, part) {
			switch g.subjects[part].Kind {
			case "System":
				scopes = append(scopes, part)
				return
			case "Component":
				scopes = append(scopes, part)
				part = g.Enclosing(part)
			default:
				return
			}
		}
	}
	add(g.Enclosing(id))
	for e := range g.Outgoing(id) {
		if e.Projection == "Requirement.applies_to" || e.Projection == "Rule.applies_to" {
			add(e.Object)
		}
	}
	return scopes
}

// Interactions returns declared partners in authored order, including parts
// that may be visible as peers inside a larger boundary.
func (g *Specification) Interactions(id string) []string {
	return slices.Clone(Strings(g.resolver.index[id]["interacts_with"]))
}

// Boundary opens one level of declared structure. Interactions inside this
// boundary remain traceable but do not make a constituent an outside partner.
type Boundary struct {
	Subsystems, Components, Provided, Required, Partners []string
}

func (g *Specification) Boundary(id string) Boundary {
	r := g.resolver.index[id]
	b := Boundary{Provided: slices.Clone(Strings(r["provided_interfaces"])), Required: slices.Clone(Strings(r["required_interfaces"]))}
	for _, element := range g.snapshot.Elements {
		s := g.subjects[String(element, "id")]
		if s.Parent != id || !s.Selected {
			continue
		}
		switch s.Kind {
		case "System":
			b.Subsystems = append(b.Subsystems, s.ID)
		case "Component":
			b.Components = append(b.Components, s.ID)
		}
	}
	for _, target := range g.Interactions(id) {
		if !g.Inside(target, id) {
			b.Partners = append(b.Partners, target)
		}
	}
	return b
}
