package rule

import (
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// Check suggests missing content without verifying authority or compliance.
func Check(spec *Rule) []diagnostic.Diagnostic {
	blank := specfile.NewBlankSections(spec.Path, spec.Location, spec.SectionLocations)
	blank.Suggest("rule.statement", "Statement", spec.Statement, "State what counts, what is allowed, or what must happen.")
	blank.Suggest("rule.applies-to", "Applies to", spec.Applicability, "Describe the activity, subjects, and conditions the rule covers.")
	blank.Suggest("rule.rationale", "Rationale", spec.Rationale, "Explain why the rule exists.")
	blank.Suggest("rule.authority", "Authority", spec.Authority, "Identify the policy, decision, agreement, or other source establishing the rule.")
	return blank.Advice
}
