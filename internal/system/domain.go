package system

import (
	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

var DomainLayout = specfile.Layout{Kind: "domain", Collection: "domains", Suffix: ".domain.spec.md", SlugExample: "commitment-follow-up"}

var DomainForm = specfile.Form[*metadata](DomainLayout.Kind)

type Domain struct {
	Name       string
	ID         string
	References *specfile.ReferenceDocument
}

func ParseDomain(input *specfile.Markdown) (*Domain, error) {
	var meta metadata
	doc, err := DomainForm.Outline(input, &meta)
	if err != nil {
		return nil, err
	}
	var ids specfile.Identifiers
	if err := ids.Register(meta.ID, DomainLayout.Kind, input.MetadataLocation("id")); err != nil {
		return nil, err
	}
	ids.AddAnchors(doc.Anchors)
	if err := doc.ValidateReferences(); err != nil {
		return nil, err
	}
	seen := map[string]diagnostic.Location{}
	for _, s := range doc.Sections {
		switch s.Title {
		case "Glossary":
			location := doc.Location(s.Start, s.Title)
			if prev, ok := seen[s.Title]; ok {
				return nil, diagnostic.Error("structure.duplicate-section", "duplicate "+s.Title+" section", location, prev)
			}
			seen[s.Title] = location
		}
	}
	return &Domain{Name: doc.Name, ID: meta.ID, References: doc.References()}, nil
}

func ReadDomain(path string) (*Domain, error) {
	return readDomain(&specfile.SourceSet{}, path)
}

func readDomain(files *specfile.SourceSet, path string) (*Domain, error) {
	spec, _, err := specfile.ReadMember(files, DomainLayout, path, ParseDomain)
	return spec, err
}

func DomainCheckType() check.Type {
	return check.ReadType(DomainLayout, readDomain, func(spec *Domain) *specfile.ReferenceDocument { return spec.References }, nil)
}

func InitDomain(path, slug string) (string, error) {
	const draft = `---
type: domain-spec
---

# New domain

Describe the business activity and its scope.
`
	return DomainLayout.Create(path, slug, draft)
}
