package verification

import (
	"slices"
	"testing"

	"github.com/dotspec-md/dotspec/internal/model"
)

func TestAssessmentByProcedure(t *testing.T) {
	subject := model.VerificationSubject{ID: "r", Address: "reservation.md", Procedures: []model.Declaration{
		{ID: "reply", Target: "check#reply"}, {ID: "alias", Target: "check#reply"}, {ID: "booking", Target: "check#booking"},
	}}
	selected := Context{ProductRevision: "new", Conditions: "confirmed first", SpecificationRevision: "v2"}
	evidence := Evidence{Selection: selected}
	for _, outcome := range []string{"pass", "inconclusive", "fail"} {
		evidence.Results = append(evidence.Results, Result{Context: selected, Subject: subject.Address, Procedure: "check#reply", Outcome: outcome, Observation: outcome + ".log"})
	}
	for _, other := range []Context{
		{ProductRevision: "old", Conditions: selected.Conditions, SpecificationRevision: "v2"},
		{ProductRevision: "new", Conditions: "simultaneous", SpecificationRevision: "v2"},
		{ProductRevision: "new", Conditions: selected.Conditions, SpecificationRevision: "v1"},
		{ProductRevision: "new", Conditions: selected.Conditions},
		{},
	} {
		evidence.Results = append(evidence.Results, Result{Context: other, Subject: subject.Address, Procedure: "check#booking", Outcome: "pass"})
	}
	evidence.Results = append(evidence.Results, Result{Context: selected, Subject: subject.Address, Procedure: "unrelated", Outcome: "pass"})
	assessment, err := assess([]model.VerificationSubject{subject}, true, evidence)
	if err != nil {
		t.Fatal(err)
	}
	checks := assessment.Subjects["r"]
	if len(checks) != 3 || !slices.Equal(checks[0].DeclarationIDs, []string{"reply", "alias"}) || checks[0].Missing || len(checks[0].Observations) != 3 {
		t.Fatal(checks)
	}
	for i, run := range checks[0].Observations {
		if !run.Matching || run.Result != evidence.Results[i] {
			t.Fatal(run)
		}
	}
	if !checks[1].Missing || len(checks[1].Observations) != 5 || checks[2].Missing {
		t.Fatal(checks)
	}
	for _, p := range checks[1:] {
		for _, run := range p.Observations {
			if run.Matching {
				t.Fatal(run)
			}
		}
	}
	selected.SpecificationRevision = ""
	if compare(subject, evidence.Results, selected)[1].Missing {
		t.Fatal("unspecified specification revision narrowed the comparison")
	}
	if compare(subject, nil, Context{})[0].Missing {
		t.Fatal("gap without a selection")
	}
}

func TestNativeSuiteAndUnknownSubject(t *testing.T) {
	ctx := Context{ProductRevision: "v2", Conditions: "confirmed first"}
	s := model.VerificationSubject{ID: "native", Address: "booking.md#suite", Native: "cases.feature"}
	other := model.VerificationSubject{ID: "other", Address: "other.md", Procedures: []model.Declaration{{ID: "second", Target: s.Native}}}
	evidence := Evidence{Selection: ctx, Results: []Result{{Context: ctx, Subject: s.Address, Procedure: s.Native, Outcome: "inconclusive"}}}
	got, err := assess([]model.VerificationSubject{s, other}, true, evidence)
	if err != nil {
		t.Fatal(err)
	}
	check := got.Subjects[s.ID][0]
	if check.Missing || !check.Observations[0].Matching || !got.Subjects[other.ID][0].Missing {
		t.Fatal(got)
	}
	if _, err = assess(nil, true, evidence); err == nil {
		t.Fatal("unknown subject accepted")
	}
	if partial, err := assess(nil, false, evidence); err != nil || len(partial.Subjects) != 0 {
		t.Fatal(partial, err)
	}
}
