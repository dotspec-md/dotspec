package model

import (
	"iter"
	"slices"
	"strings"
)

// Relationship is a resolved claim in the metamodel. The projection
// distinguishes, for example, feature grouping from support for an outcome.
type Relationship struct {
	Subject    string `json:"subject"`
	Projection string `json:"projection_path"`
	Object     string `json:"object"`
}

// Reference retains each authored occurrence, including citations that make
// no relationship claim. Target is empty when resolution is deferred.
type Reference struct {
	ID, Owner, Field, Role, Authored, Target string
	Start, End                               int
}

type relationshipIndex struct {
	edges              []Relationship
	outgoing, incoming map[string][]Relationship
	citations          map[string][]Reference
}

type assessmentKey struct{ system, domain string }
type DomainAssessment struct{ ID, System, Domain, Role string }

func (g *Specification) indexRelationships() {
	x := &g.graph
	x.outgoing = map[string][]Relationship{}
	x.incoming = map[string][]Relationship{}
	x.citations = map[string][]Reference{}
	g.assessments = map[assessmentKey]DomainAssessment{}
	g.responsibilities = map[string][]Reference{}
	g.contracts = map[string][]string{}
	for _, r := range g.snapshot.Elements {
		if r["kind"] == "DomainAssessment" && String(r, "assessed_domain") != "" {
			a := DomainAssessment{ID: String(r, "id"), System: String(r, "owner"), Domain: String(r, "assessed_domain"), Role: String(r, "strategic_role")}
			g.assessments[assessmentKey{a.System, a.Domain}] = a
		}
	}
	for _, projection := range compiledModel().catalog.Projections {
		parent, field, _ := strings.Cut(projection, ".")
		for _, element := range g.snapshot.Elements {
			if !designKind(String(element, "kind"), parent) {
				continue
			}
			for _, target := range valuesAt(element, field) {
				e := Relationship{Subject: String(element, "id"), Projection: projection, Object: target}
				x.edges = append(x.edges, e)
				x.outgoing[e.Subject] = append(x.outgoing[e.Subject], e)
				x.incoming[e.Object] = append(x.incoming[e.Object], e)
			}
		}
	}
	for _, r := range g.snapshot.References {
		span := Object(r["span"])
		ref := Reference{ID: String(r, "id"), Owner: String(r, "context_owner"), Field: String(r, "context_field"), Role: String(r, "role"), Authored: String(r, "authored_target"), Target: String(Object(r["resolution"]), "target"), Start: Number(span["start"]), End: Number(span["end"])}
		if ref.Target == "" {
			continue
		}
		x.citations[ref.Target] = append(x.citations[ref.Target], ref)
		if ref.Role == "domain_responsibilities" && g.subjects[ref.Target].Kind == "Domain" {
			g.responsibilities[ref.Owner] = append(g.responsibilities[ref.Owner], ref)
		}
		if ref.Field == "contracts.content" {
			// Only a declaration or its exact heading designates an interface.
			target := g.resolver.index[ref.Target]
			if target["kind"] != "Interface" && target["kind"] != "SourceFragment" {
				continue
			}
			for _, match := range g.resolver.promote(target, []string{"Interface"}) {
				g.contracts[ref.Owner] = appendUnique(g.contracts[ref.Owner], String(match, "id"))
			}
		}
	}
}

func (g *Specification) Relationships() iter.Seq[Relationship] { return slices.Values(g.graph.edges) }
func (g *Specification) Outgoing(id string) iter.Seq[Relationship] {
	return slices.Values(g.graph.outgoing[id])
}
func (g *Specification) Incoming(id string) iter.Seq[Relationship] {
	return slices.Values(g.graph.incoming[id])
}
func (g *Specification) ReferencedBy(target string) iter.Seq[Reference] {
	return slices.Values(g.graph.citations[target])
}

// Assessment is local to one system. An ancestor's assessment does not
// classify a domain on behalf of a subsystem.
func (g *Specification) Assessment(system, domain string) (DomainAssessment, bool) {
	a, ok := g.assessments[assessmentKey{system, domain}]
	return a, ok
}
func (g *Specification) Responsibilities(id string) []Reference {
	return slices.Clone(g.responsibilities[id])
}
func (g *Specification) ContractInterfaces(id string) []string { return slices.Clone(g.contracts[id]) }
