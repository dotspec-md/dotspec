package model

import (
	"testing"

	"github.com/dotspec-md/dotspec/internal/testproject"
)

func needsFixture(t *testing.T) string {
	t.Helper()
	return testproject.Open(t, "user-needs")
}

func TestNeedsRelationshipsAndEvidence(t *testing.T) {
	root := needsFixture(t)
	result := conformanceExport(t, root)
	if result.ExitCode != 0 {
		t.Fatal(result.Snapshot.Diagnostics)
	}
	s := result.Snapshot
	checkSourceText(t, s)
	outcome := designRecord(t, s, "DesiredOutcome", "Timely awareness")
	j := designRecord(t, s, "Job", "Reach work predictably")
	if outcome["owner"] != j["id"] || len(Strings(outcome["applies_to"])) != 2 {
		t.Fatal(outcome)
	}
	forged := cloneSnapshot(t, s)
	designRecord(t, forged, "DesiredOutcome", "Timely awareness")["applies_to"] = []string{String(j, "id")}
	requireFinding(t, forged, "shape.invalid")
}

func TestNeedsReferencesRejectWrongKindsAndPreserveUnresolvedNarrative(t *testing.T) {
	for _, tc := range []struct {
		name, old, replacement string
		invalid                bool
	}{
		{"wrong support target", "[Timely awareness](../jobs/reach-work.job.spec.md#timely-awareness)", "[Notify affected commuters](../requirements/notify-commuters.requirement.spec.md)", true},
		{"support in prose", "[Timely awareness](../jobs/reach-work.job.spec.md#timely-awareness)", "Help commuters decide whether they need to change plans.", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := needsFixture(t)
			traceEdit(t, root, "specs/features/disruption-alerts.feature.spec.md", tc.old, tc.replacement)
			result := conformanceExport(t, root)
			if (result.ExitCode != 0) != tc.invalid {
				t.Fatal(result.Snapshot.Diagnostics)
			}
			checkSourceText(t, result.Snapshot)
		})
	}
}
