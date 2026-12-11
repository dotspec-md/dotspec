package specdoc

import (
	"strings"

	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Shared section definitions bind authored content and directory membership.
// Each layout takes value copies and supplies their order, nesting and navigation.
var (
	overviewLead      = overviewSection{sources: []string{"description"}}
	purpose           = overviewSection{title: "Purpose", level: 2, sources: []string{"purpose"}}
	overview          = overviewSection{title: "Overview", level: 2, sources: []string{"overview"}}
	goals             = overviewSection{title: "Goals", level: 2, sources: []string{"goals"}}
	domains           = overviewSection{title: "Domains", level: 2, sources: []string{"domain_strategy"}}
	contributions     = overviewSection{title: "Domain responsibilities", level: 2, sources: []string{"domain_responsibilities"}, omitEmptyPassages: true}
	stakeholders      = overviewSection{title: "Stakeholders", level: 2, sources: []string{"stakeholder_roles"}}
	features          = overviewDirectory("Feature")
	concepts          = overviewDirectory("Concept", "concept_uses")
	synchronizations  = overviewDirectory("Synchronization", "synchronizations")
	qualityAttributes = overviewSection{title: "Quality Attributes", collection: collectionTitle("SystemQualityAttribute"), level: 2}
)

var overviewReferences = []overviewSection{
	{title: "Adopts", level: 2, sources: []string{"adopts"}},
	{title: "Implementation", level: 2, sources: []string{"implementation"}},
	{title: "Open questions", level: 2, sources: []string{"open_questions"}},
	{title: "Glossary", level: 2, sources: []string{"glossary"}},
	{title: "Project references", level: 2, sources: []string{"project_references"}},
	{title: "Reference", level: 2, sources: []string{"related_specifications", "specification_system", "authority_and_evidence", "evidence", "supports", "derived_from", "relies_on"}},
}

// A directory section takes its title from the collection that lists kind, so
// the outline and the collection cannot drift apart.
func overviewDirectory(kind string, sources ...string) overviewSection {
	title := collectionTitle(kind)
	return overviewSection{title: title, collection: title, level: 2, sources: sources}
}

// The model orders the document types. An overview also places inline material
// beside the type that describes it, with a second row for the system boundary.
func overviewOutline(s *subject, architecture []overviewSection) []overviewSection {
	system := s.kind() == "System"
	var boundary []overviewSection
	if system {
		contextField := func(field string, level int) overviewSection {
			return overviewSection{title: sentenceCase(strings.ReplaceAll(field, "_", " ")), level: level, sources: []string{field}, omitEmptyPassages: true}
		}
		boundary = []overviewSection{
			contextField("scope", 2), contextField("out_of_scope", 3), domains, contributions,
			contextField("environment", 2), contextField("assumptions", 2), contextField("constraints", 2),
		}
	}

	sections := []overviewSection{overviewLead}
	for _, group := range specfile.SpecificationGroups() {
		var first, second []overviewSection
		for _, class := range group.Members {
			switch class {
			case "System":
				first = append(first, purpose, overview)
				if system {
					first = append(first, goals, stakeholders)
				} else {
					first = append(first,
						overviewSection{title: "Responsibilities", level: 2, sources: []string{"responsibilities"}},
						contributions,
						overviewSection{title: "Scope", level: 2, sources: []string{"boundary_description", "out_of_scope"}},
					)
				}
			case "Domain":
				second = append(second, boundary...)
			case "Job", "Rule", "UseCase", "Requirement":
				directory := overviewDirectory(class)
				// Component collections have their own index unless a native
				// declaration needs a home in the overview.
				idx := s.indexes[directory.collection]
				if system || idx != nil && idx.hasDeclarations {
					if system && class == "Rule" {
						second = append(second, directory)
					} else {
						first = append(first, directory)
					}
				}
			case "Feature":
				first = append(first, features)
			case "SystemQualityAttribute":
				first = append(first, qualityAttributes)
			case "QualityModel":
				// Reusable models are linked from the system footer.
			case "Concept":
				first = append(first, concepts, synchronizations)
			case "Component":
				first = append(first, architecture...)
				first = append(first, overviewSection{title: "Contracts", collection: "Contracts", level: 2, sources: []string{"contracts"}})
			}
		}
		for row, items := range [][]overviewSection{first, second} {
			for _, item := range items {
				item.group, item.row = group.Title, row
				sections = append(sections, item)
			}
		}
	}
	return append(sections, overviewReferences...)
}
