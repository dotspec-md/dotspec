// Package usecase reads and discovers actor-goal use cases.
package usecase

import (
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

var Layout = specfile.Layout{Kind: "use-case", Collection: "use-cases", Suffix: ".use-case.spec.md", SlugExample: "check-specifications"}

var Form = specfile.Form[*metadata](Layout.Kind)

type metadata struct {
	specfile.Metadata `yaml:",inline"`
	ID                string `yaml:"id"`
}

const Template = `---
type: use-case-spec
---

# New use case

## Goal

Name what the primary actor wants to accomplish, using an active verb phrase.

## System boundary

Name the system whose external behavior this use case describes.

## Primary actor

Identify the role pursuing the goal.

## Goal level

Identify the level: summary (kite), user task (sea), or subfunction (fish).

## Main success scenario

Describe what the actor does and how the system responds.

## Success guarantees

What must hold after success? How can the actor tell?

## Extensions

### An alternative path

#### Condition

Describe when this alternative arises.

#### Handling

Describe the response and where the interaction continues or ends.
What must remain true even if the actor cannot reach the goal?

## Sequence

Is the order representative or required? Link any rule that requires it.
`

// UseCase retains section bodies as Markdown for the authoring commands. Model
// export separately exposes source-backed scenario and extension records. File
// ownership does not set the system boundary.
type UseCase struct {
	References           *specfile.ReferenceDocument    `json:"-"`
	ID                   string                         `json:"id,omitempty"`
	Slug                 string                         `json:"slug"`
	Name                 string                         `json:"name"`
	Goal                 string                         `json:"goal"`
	BoundaryDescription  string                         `json:"boundary_description"`
	PrimaryActor         string                         `json:"primary_actor"`
	GoalLevel            string                         `json:"goal_level"`
	Trigger              string                         `json:"trigger"`
	Preconditions        string                         `json:"preconditions"`
	SuccessGuarantees    string                         `json:"success_guarantees"`
	MainSuccessScenario  string                         `json:"main_success_scenario"`
	Extensions           string                         `json:"extensions"`
	Sequence             string                         `json:"sequence"`
	SupportingActors     string                         `json:"supporting_actors"`
	StakeholderInterests string                         `json:"stakeholder_interests"`
	MinimalGuarantees    string                         `json:"minimal_guarantees"`
	Supports             string                         `json:"supports,omitempty"`
	Markdown             string                         `json:"markdown"`
	Path                 string                         `json:"path"`
	Location             diagnostic.Location            `json:"location"`
	SectionLocations     map[string]diagnostic.Location `json:"-"`
}

func Read(path string) (*UseCase, error) {
	return readFrom(&specfile.SourceSet{}, path)
}

func readFrom(files *specfile.SourceSet, path string) (*UseCase, error) {
	spec, slug, err := specfile.ReadMember(files, Layout, path, ParseMarkdown)
	if err != nil {
		return nil, err
	}
	spec.Slug, spec.Path = slug, path
	spec.Location.Path = path
	return spec, nil
}

// Parse accepts unfinished content, but rejects ambiguous document structure
// and unresolved same-document references. Check commands resolve file links.
func Parse(data []byte) (*UseCase, error) {
	return ParseMarkdown(specfile.NewMarkdown(data))
}

func ParseMarkdown(input *specfile.Markdown) (*UseCase, error) {
	var meta metadata
	doc, err := Form.Outline(input, &meta)
	if err != nil {
		return nil, err
	}
	spec := &UseCase{ID: meta.ID, Name: doc.Name, Markdown: strings.TrimSpace(string(doc.Source)), Location: doc.NameLocation, SectionLocations: make(map[string]diagnostic.Location)}
	var ids specfile.Identifiers
	if err := ids.Register(spec.ID, "use case", input.MetadataLocation("id")); err != nil {
		return nil, err
	}
	ids.AddAnchors(doc.Anchors)
	fields := map[string]*string{
		"Goal": &spec.Goal, "System boundary": &spec.BoundaryDescription,
		"Primary actor": &spec.PrimaryActor, "Goal level": &spec.GoalLevel,
		"Trigger": &spec.Trigger, "Preconditions": &spec.Preconditions,
		"Supporting actors": &spec.SupportingActors, "Stakeholder interests": &spec.StakeholderInterests,
		"Minimal guarantees": &spec.MinimalGuarantees,
		"Success guarantees": &spec.SuccessGuarantees, "Main success scenario": &spec.MainSuccessScenario,
		"Extensions": &spec.Extensions, "Sequence": &spec.Sequence, "Supports": &spec.Supports,
	}
	if err := doc.Capture(fields, spec.SectionLocations); err != nil {
		return nil, err
	}
	if err := doc.ValidateReferences(); err != nil {
		return nil, err
	}
	spec.References = doc.References()
	return spec, nil
}
