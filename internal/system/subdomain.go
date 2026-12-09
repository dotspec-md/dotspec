package system

import (
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Subdomain is a business concern assessed from the declaring system's perspective.
type Subdomain struct {
	Name               string `json:"name"`
	BusinessActivity   string `json:"business_activity,omitempty"`
	StrategicRole      string `json:"strategic_role,omitempty"`
	StrategicRationale string `json:"strategic_rationale,omitempty"`
	RoleEnd            int    `json:"-"` // normalized source offset separating the activity and rationale
}

func (s *System) readSubdomains(doc *specfile.Outline, section *specfile.Section) error {
	for _, entry := range section.Children {
		fields, err := doc.ReadFields(entry.Title, entry, "Strategic role")
		if err != nil {
			return err
		}
		end := doc.IntroEnd(entry)
		item := Subdomain{Name: entry.Title}
		if value, assigned := fields.Values["Strategic role"]; assigned {
			item.StrategicRole = strings.ToLower(value)
			location := fields.Locations["Strategic role"]
			roles := specfile.EnumValues("StrategicRole")
			if !slices.Contains(roles, item.StrategicRole) {
				return diagnostic.Error("subdomain.strategic-role", "Choose a strategic role from "+strings.Join(roles, ", ")+", or omit the field while the subdomain is unassessed.", location)
			}
			boundary := fields.EndOffsets["Strategic role"]
			item.RoleEnd = len(doc.Original) - len(doc.Source) + boundary
			item.StrategicRationale = strings.TrimSpace(string(doc.Source[boundary:end]))
			end = boundary
			if item.StrategicRationale == "" {
				s.advice = append(s.advice, diagnostic.Advice("subdomain.rationale", "After Strategic role, explain why this work has that role for this system.", location))
			}
		}
		item.BusinessActivity = fields.Strip(doc, entry.ContentStart, end)
		s.Subdomains = append(s.Subdomains, item)
	}
	return nil
}
