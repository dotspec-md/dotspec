package system

import (
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// DomainAssessment records the declaring system’s strategy for a linked domain.
type DomainAssessment struct {
	Name               string `json:"name"`
	Target             string `json:"target"`
	StrategicRole      string `json:"strategic_role,omitempty"`
	StrategicRationale string `json:"strategic_rationale,omitempty"`
}

func (s *System) readDomainStrategy(doc *specfile.Outline, section *specfile.Section) error {
	seen := map[string]bool{}
	for _, entry := range section.Children {
		links := doc.HeadingLinks(entry)
		loc := doc.Location(entry.Start, entry.Title)
		if len(links) != 1 {
			return diagnostic.Error("domain.target", "Link the assessment heading to one domain specification.", loc)
		}
		u, err := url.Parse(links[0].Destination)
		if err != nil || !specfile.IsDomainTarget(u) {
			return diagnostic.Error("domain.target", "Link to a domain specification.", loc)
		}
		key := path.Clean(u.Path)
		if seen[key] {
			return diagnostic.Error("domain.target", "Assess each domain once per system.", loc)
		}
		seen[key] = true
		fields, err := doc.ReadFields(entry.Title, entry, "Strategic role")
		if err != nil {
			return err
		}

		item := DomainAssessment{Name: entry.Title, Target: links[0].Destination, StrategicRationale: fields.Strip(doc, entry.ContentStart, doc.IntroEnd(entry))}
		if value, assigned := fields.Values["Strategic role"]; assigned {
			item.StrategicRole = strings.ToLower(value)
			location := fields.Locations["Strategic role"]
			roles := specfile.EnumValues("StrategicRole")
			if !slices.Contains(roles, item.StrategicRole) {
				return diagnostic.Error("domain.strategic-role", "Choose a strategic role from "+strings.Join(roles, ", ")+", or omit the field while the domain is unassessed.", location)
			}
			if item.StrategicRationale == "" {
				s.advice = append(s.advice, diagnostic.Advice("domain.rationale", "After Strategic role, explain why this work has that role for this system.", location))
			}
		}

		s.DomainStrategy = append(s.DomainStrategy, item)
	}
	return nil
}
