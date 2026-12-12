// Package speckinds registers the built-in authoring and inspection policies.
// No command parser or report renderer participates in this table.
package speckinds

import (
	"cmp"
	"slices"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/concept"
	"github.com/dotspec-md/dotspec/internal/job"
	"github.com/dotspec-md/dotspec/internal/qualitymodel"
	"github.com/dotspec-md/dotspec/internal/requirement"
	"github.com/dotspec-md/dotspec/internal/rule"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/system"
	"github.com/dotspec-md/dotspec/internal/usecase"
)

type Definition struct {
	check.Type
	Description, Plural string
	FrontmatterFields   func() []string
	Heading             func(string) (string, error)
	Create              func(dir, value, partOf string) (string, error)
	// The first matching layout wins. Keep inspection and exported scope order
	// independent of the order used to introduce kinds to authors.
	precedence int
}

// heading reads a specification's heading through its kind's reader.
func heading[T any](read func(string) (*T, error), name func(*T) string) func(string) (string, error) {
	return func(path string) (string, error) {
		spec, err := read(path)
		if err != nil {
			return "", err
		}
		return name(spec), nil
	}
}

func ordinary(create func(string, string) (string, error)) func(string, string, string) (string, error) {
	return func(dir, slug, _ string) (string, error) { return create(dir, slug) }
}

// Definitions returns the built-in policies. The model supplies reading order.
func Definitions() []Definition {
	return []Definition{
		{
			Type: system.CheckType(), precedence: 2, FrontmatterFields: system.Form.FrontmatterFields,
			Description: "Describe a system's purpose, scope, and context", Plural: "systems",

			Create: system.InitSubsystem,
		},
		{
			Type: system.ComponentCheckType(), precedence: 3, FrontmatterFields: system.ComponentForm.FrontmatterFields,
			Description: "Describe a part of a system and its responsibilities", Plural: "components",

			Create: system.InitComponent,
		},
		{
			Type: system.DomainCheckType(), precedence: 5, FrontmatterFields: system.DomainForm.FrontmatterFields,
			Description: "Define an area of business activity", Plural: "domains",
			Heading: heading(system.ReadDomain, func(s *system.Domain) string { return s.Name }),
			Create:  ordinary(system.InitDomain),
		},
		{
			Type: system.FeatureCheckType(), precedence: 4, FrontmatterFields: system.FeatureForm.FrontmatterFields,
			Description: "Describe what a feature enables and why it matters", Plural: "features",
			Heading: heading(system.ReadFeature, func(s *system.Feature) string { return s.Name }),
			Create:  ordinary(system.InitFeature),
		},
		{
			Type: job.CheckType(), precedence: 7, FrontmatterFields: job.Form.FrontmatterFields,
			Description: "Define jobs to be done (JTBDs)", Plural: "jobs",
			Heading: heading(job.Read, func(s *job.Job) string { return s.Name }),
			Create:  ordinary(job.Init),
		},
		{
			Type: usecase.CheckType(), precedence: 8, FrontmatterFields: usecase.Form.FrontmatterFields,
			Description: "Describe actor goals and interactions with a system", Plural: "use cases",
			Heading: heading(usecase.Read, func(s *usecase.UseCase) string { return s.Name }),
			Create:  ordinary(usecase.Init),
		},
		{
			Type: concept.CheckType(), precedence: 9, FrontmatterFields: concept.Form.FrontmatterFields,
			Description: "Describe purposeful product behavior through state and actions", Plural: "concepts",
			Heading: heading(concept.Read, func(s *concept.Concept) string { return s.Name }),
			Create:  ordinary(concept.Init),
		},
		{
			Type: rule.CheckType(), precedence: 1, FrontmatterFields: rule.Form.FrontmatterFields,
			Description: "State what governs a decision independently of its enforcement", Plural: "rules",
			Heading: heading(rule.Read, func(s *rule.Rule) string { return s.Name }),
			Create:  ordinary(rule.Init),
		},
		{
			Type: requirement.CheckType(), precedence: 10, FrontmatterFields: requirement.Form.FrontmatterFields,
			Description: "Specify required results, rules, properties, and restrictions", Plural: "requirements",
			Heading: heading(requirement.Read, func(s *requirement.Requirement) string { return s.Name }),
			Create:  ordinary(requirement.Init),
		},
		{
			Type: system.AttributeCheckType(), precedence: 6, FrontmatterFields: system.AttributeForm.FrontmatterFields,
			Description: "Adopt a quality attribute for a system, blank or from a quality model", Plural: "quality attributes",
			Heading: heading(system.ReadQualityAttribute, func(s *system.AttributeDocument) string { return s.Name }),
		},
		{
			Type: qualitymodel.CheckType(), precedence: 0, FrontmatterFields: qualitymodel.Form.FrontmatterFields,
			Description: "Define reusable quality attributes for systems to adopt", Plural: "quality models",
			Heading: heading(qualitymodel.Read, func(s *qualitymodel.QualityModel) string { return s.Name }),
			Create:  ordinary(qualitymodel.Init),
		},
	}
}

// AuthoringGroup presents the commands for one group of document types.
type AuthoringGroup struct {
	Title       string
	Definitions []Definition
}

func AuthoringGroups() []AuthoringGroup {
	byName := map[string]Definition{}
	for _, def := range Definitions() {
		byName[def.Layout.Kind] = def
	}
	var groups []AuthoringGroup
	for _, group := range specfile.SpecificationGroups() {
		section := AuthoringGroup{Title: group.Title}
		for _, kind := range group.Kinds() {
			section.Definitions = append(section.Definitions, byName[kind])
		}
		groups = append(groups, section)
	}
	return groups
}

// All is the inspection projection of the same definitions.
func All() []check.Type {
	defs := Definitions()
	slices.SortFunc(defs, func(a, b Definition) int { return cmp.Compare(a.precedence, b.precedence) })
	types := make([]check.Type, len(defs))
	for i, def := range defs {
		types[i] = def.Type
	}
	return types
}
