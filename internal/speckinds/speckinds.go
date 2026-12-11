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

// DraftOptions contains the choices for a single new declaration. Quality
// attribute adoption is a separate operation that can write several files.
type DraftOptions struct {
	PartOf, Template, Attribute, From string
}

type Definition struct {
	check.Type
	Description, Plural, Guidance string
	FrontmatterFields             func() []string
	heading                       func(string) (string, error)
	tree                          func(string) ([]Entry, error)
	Create                        func(dir, value string, options DraftOptions) (string, error)
	// The first matching layout wins. Keep inspection and exported scope order
	// independent of the order used to introduce kinds to authors.
	precedence int
}

func ordinary(create func(string, string) (string, error)) func(string, string, DraftOptions) (string, error) {
	return func(dir, slug string, _ DraftOptions) (string, error) { return create(dir, slug) }
}

// Definitions returns the built-in policies. The model supplies reading order.
func Definitions() []Definition {
	return []Definition{
		{
			Type: system.CheckType(), precedence: 2, FrontmatterFields: system.Form.FrontmatterFields,
			Description: "Describe a system's purpose, scope, and context", Plural: "systems",
			Guidance: "Edit Description, Purpose, and Scope. Keep the filename in sync if you rename the system.",
			tree:     systemEntries,
			Create: func(dir, value string, o DraftOptions) (string, error) {
				return system.InitSubsystem(dir, value, o.PartOf)
			},
		},
		{
			Type: system.ComponentCheckType(), precedence: 3, FrontmatterFields: system.ComponentForm.FrontmatterFields,
			Description: "Describe a part of a system and its responsibilities", Plural: "components",
			tree: componentEntries,
			Create: func(dir, value string, o DraftOptions) (string, error) {
				return system.InitComponent(dir, value, o.PartOf)
			},
		},
		{
			Type: system.DomainCheckType(), precedence: 5, FrontmatterFields: system.DomainForm.FrontmatterFields,
			Description: "Define an area of business activity", Plural: "domains",
			Guidance: "Describe the business activity and any domain-specific vocabulary.",
			heading:  heading(system.ReadDomain, func(s *system.Domain) string { return s.Name }),
			Create:   ordinary(system.InitDomain),
		},
		{
			Type: system.FeatureCheckType(), precedence: 4, FrontmatterFields: system.FeatureForm.FrontmatterFields,
			Description: "Describe what a feature enables and why it matters", Plural: "features",
			heading: heading(system.ReadFeature, func(s *system.Feature) string { return s.Name }),
			Create:  ordinary(system.InitFeature),
		},
		{
			Type: job.CheckType(), precedence: 7, FrontmatterFields: job.Form.FrontmatterFields,
			Description: "Define jobs to be done (JTBDs)", Plural: "jobs",
			Guidance: "Describe what the performer wants to accomplish and how they judge success.",
			heading:  heading(job.Read, func(s *job.Job) string { return s.Name }),
			Create:   ordinary(job.Init),
		},
		{
			Type: usecase.CheckType(), precedence: 8, FrontmatterFields: usecase.Form.FrontmatterFields,
			Description: "Describe actor goals and interactions with a system", Plural: "use cases",
			Guidance: "Edit the actor goal and system boundary. Add success criteria, scenarios, and extensions as they become known.",
			heading:  heading(usecase.Read, func(s *usecase.UseCase) string { return s.Name }),
			Create: func(dir, value string, o DraftOptions) (string, error) {
				return usecase.InitTemplate(dir, value, o.Template)
			},
		},
		{
			Type: concept.CheckType(), precedence: 9, FrontmatterFields: concept.Form.FrontmatterFields,
			Description: "Describe purposeful product behavior through state and actions", Plural: "concepts",
			Guidance: "Describe the purpose, state, actions, and operational principle as they become known.",
			heading:  heading(concept.Read, func(s *concept.Concept) string { return s.Name }),
			Create:   ordinary(concept.Init),
		},
		{
			Type: rule.CheckType(), precedence: 1, FrontmatterFields: rule.Form.FrontmatterFields,
			Description: "State what governs a decision independently of its enforcement", Plural: "rules",
			Guidance: "Describe the rule, applicability, rationale, authority, and exceptions as they become known.",
			heading:  heading(rule.Read, func(s *rule.Rule) string { return s.Name }),
			Create:   ordinary(rule.Init),
		},
		{
			Type: requirement.CheckType(), precedence: 10, FrontmatterFields: requirement.Form.FrontmatterFields,
			Description: "Specify required results, rules, properties, and restrictions", Plural: "requirements",
			Guidance: "Describe the scope, statement, any criterion, rationale, and verification as they become known.",
			heading:  heading(requirement.Read, func(s *requirement.Requirement) string { return s.Name }),
			Create: func(dir, value string, o DraftOptions) (string, error) {
				return requirement.InitWithAttribute(dir, value, o.Attribute)
			},
		},
		{
			Type: system.AttributeCheckType(), precedence: 6, FrontmatterFields: system.AttributeForm.FrontmatterFields,
			Description: "Adopt a quality attribute for a system, blank or from a quality model", Plural: "quality attributes",
			heading: heading(system.ReadQualityAttribute, func(s *system.AttributeDocument) string { return s.Name }),
		},
		{
			Type: qualitymodel.CheckType(), precedence: 0, FrontmatterFields: qualitymodel.Form.FrontmatterFields,
			Description: "Define reusable quality attributes for systems to adopt", Plural: "quality models",
			heading: heading(qualitymodel.Read, func(s *qualitymodel.QualityModel) string { return s.Name }),
			Create:  func(dir, value string, o DraftOptions) (string, error) { return qualitymodel.Init(dir, value, o.From) },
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
