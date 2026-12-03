// Package rule reads rules independently of their enforcement.
package rule

import (
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

var Layout = specfile.Layout{Kind: "rule", Collection: "rules", Suffix: ".rule.spec.md", SlugExample: "purchase-approval"}

var Form = specfile.Form[*metadata](Layout.Kind)

type metadata struct {
	specfile.Metadata `yaml:",inline"`
	ID                string `yaml:"id"`
}

const Template = `---
type: rule-spec
---

# New rule

## Statement

State what counts, what is allowed, or what must happen.

## Applies to

Describe the activity, subjects, and conditions the rule covers.

## Rationale

Explain why this rule exists and the purpose it serves.

## Authority

Identify the policy, decision, agreement, or other source establishing the rule.

## Exceptions

Describe explicit qualifications or link to exception rules, if any are known.

## Related specifications

Link to software requirements or use cases that address this rule. Describe their role;
a link alone does not establish enforcement or compliance.
`

// Rule states a governing decision independently of its enforcement.
type Rule struct {
	References            *specfile.ReferenceDocument    `json:"-"`
	ID                    string                         `json:"id,omitempty"`
	Slug                  string                         `json:"slug"`
	Name                  string                         `json:"name"`
	Statement             string                         `json:"statement"`
	Applicability         string                         `json:"applicability"`
	Rationale             string                         `json:"rationale"`
	Authority             string                         `json:"authority"`
	Exceptions            string                         `json:"exceptions"`
	RelatedSpecifications string                         `json:"related_specifications"`
	Markdown              string                         `json:"markdown"`
	Path                  string                         `json:"path"`
	Location              diagnostic.Location            `json:"location"`
	SectionLocations      map[string]diagnostic.Location `json:"-"`
}

func Read(path string) (*Rule, error) {
	return readFrom(&specfile.SourceSet{}, path)
}

func readFrom(files *specfile.SourceSet, path string) (*Rule, error) {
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
func Parse(data []byte) (*Rule, error) {
	return ParseMarkdown(specfile.NewMarkdown(data))
}

func ParseMarkdown(input *specfile.Markdown) (*Rule, error) {
	var meta metadata
	doc, err := Form.Outline(input, &meta)
	if err != nil {
		return nil, err
	}
	spec := &Rule{ID: meta.ID, Name: doc.Name, Markdown: strings.TrimSpace(string(doc.Source)), Location: doc.NameLocation, SectionLocations: make(map[string]diagnostic.Location)}
	var ids specfile.Identifiers
	if err := ids.Register(spec.ID, "rule", input.MetadataLocation("id")); err != nil {
		return nil, err
	}
	ids.AddAnchors(doc.Anchors)
	fields := map[string]*string{
		"Statement": &spec.Statement, "Applies to": &spec.Applicability,
		"Rationale": &spec.Rationale, "Authority": &spec.Authority,
		"Exceptions": &spec.Exceptions, "Related specifications": &spec.RelatedSpecifications,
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
