package system

import (
	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

var FeatureLayout = specfile.Layout{Kind: "feature", Collection: "features", Suffix: ".feature.spec.md", SlugExample: "task-search"}

var FeatureForm = specfile.Form[*metadata](FeatureLayout.Kind)

type Feature struct {
	Name       string
	ID         string
	References *specfile.ReferenceDocument
}

func ParseFeature(input *specfile.Markdown) (*Feature, error) {
	var meta metadata
	doc, err := FeatureForm.Outline(input, &meta)
	if err != nil {
		return nil, err
	}
	var ids specfile.Identifiers
	if err := ids.Register(meta.ID, FeatureLayout.Kind, input.MetadataLocation("id")); err != nil {
		return nil, err
	}
	ids.AddAnchors(doc.Anchors)
	if err := doc.ValidateReferences(); err != nil {
		return nil, err
	}
	seen := map[string]diagnostic.Location{}
	for _, s := range doc.Sections {
		switch s.Title {
		case "Description", "Purpose", "Overview", "Groups", "Supports", "Specification system":
			location := doc.Location(s.Start, s.Title)
			if prev, ok := seen[s.Title]; ok {
				return nil, diagnostic.Error("structure.duplicate-section", "duplicate "+s.Title+" section", location, prev)
			}
			seen[s.Title] = location
		}
	}
	return &Feature{Name: doc.Name, ID: meta.ID, References: doc.References()}, nil
}

func ReadFeature(path string) (*Feature, error) {
	return readFeature(&specfile.SourceSet{}, path)
}

func readFeature(files *specfile.SourceSet, path string) (*Feature, error) {
	spec, _, err := specfile.ReadMember(files, FeatureLayout, path, ParseFeature)
	return spec, err
}

func FeatureCheckType() check.Type {
	kind := check.ReadType(FeatureLayout, readFeature, func(spec *Feature) *specfile.ReferenceDocument { return spec.References }, nil)
	kind.Context = CheckContext
	return kind
}

func InitFeature(path, slug string) (string, error) {
	const draft = `---
type: feature-spec
---

# New feature

## Description

Describe what someone can do with this capability.

## Purpose

Explain why someone values it in a specific situation.

## Groups

Link to the specifications that together deliver this capability.

## Supports

Link to the goal, job, step or outcome this feature serves.
`
	return FeatureLayout.Create(path, slug, draft)
}
