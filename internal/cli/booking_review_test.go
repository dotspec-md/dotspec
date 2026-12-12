package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/verification"
)

// TestBookingReview follows the published first-run example through a change
// of service. The observations come from outside dotspec.
func TestBookingReview(t *testing.T) {
	t.Chdir(t.TempDir())
	run := func(args ...string) string {
		t.Helper()
		code, out, errs := invoke(args...)
		if code != 0 {
			t.Fatalf("%v: %d %s %s", args, code, out, errs)
		}
		return out
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	require := func(text string, want ...string) {
		t.Helper()
		for _, s := range want {
			if !strings.Contains(text, s) {
				t.Fatalf("missing %q in %s", s, text)
			}
		}
	}
	const req = "specs/requirements/avoid-double-booking.requirement.spec.md"
	const page = "specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md"
	const before = "The first guest has received confirmation before the second request arrives."
	run("init", "Booking desk")
	run("new", "requirement", "avoid-double-booking")
	for _, file := range []string{"specs/booking-desk.system.spec.md", req} {
		writeFixture(t, file, run("docs", "examples/booking-desk/"+file))
	}
	run("build")
	require(read("specification/systems/booking-desk/booking-desk.system.spec-report.md"), "[Prevent a second reservation](<"+strings.TrimPrefix(page, "specification/systems/booking-desk/")+">)")
	original := read(page)
	require(original, before, "must decline a second request", "contains exactly the original reservation", "[View source](<../../../../"+req+"#prevent-a-second-reservation>)")
	writeFixture(t, page, strings.Replace(original, before, "Both requests arrive together.", 1))
	if code, _, _ := invoke("check"); code != 1 {
		t.Fatal("an altered condition in the published requirement escaped inspection")
	}
	run("build")
	if read(page) != original {
		t.Fatal("rebuild did not restore the authored condition")
	}

	const procedures = "verification:\n  - name: Decline reply\n    source: ../../review.md#reply\n  - name: Original reservation\n    source: ../../review.md#reservation\n"
	writeFixture(t, req, strings.Replace(read(req), "type: requirement-spec\n", "type: requirement-spec\n"+procedures, 1))
	writeFixture(t, "review.md", "# Procedure\n\n## Reply\n\nRead the decline.\n\n## Reservation\n\nCompare Room 12 with the original confirmation.\n")
	run("build")
	require(read(page), "Decline reply", "Original reservation")
	const missing = "No matching result for revision replacement."
	if strings.Contains(read(page), "No matching result") {
		t.Fatal("a missing result was inferred without a selection")
	}
	ctx := verification.Context{ProductRevision: "replacement", Conditions: "confirmed first", SpecificationRevision: "v2"}
	evidence := verification.Evidence{Selection: ctx, Results: []verification.Result{}}
	publish := func() string {
		t.Helper()
		for _, result := range evidence.Results {
			writeFixture(t, result.Observation, result.Outcome+" on "+result.ProductRevision+"\n")
		}
		data, err := json.Marshal(evidence)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, "verification-results.json", string(data))
		run("build")
		run("check")
		return read(page)
	}
	if text := publish(); strings.Count(text, missing) != 2 {
		t.Fatal(text)
	}
	reply := verification.Result{Subject: req, Procedure: "review.md#reply", Context: ctx, Outcome: "pass", Observation: "reply.log"}
	old := verification.Result{Subject: req, Procedure: "review.md#reservation", Context: ctx, Outcome: "pass", Observation: "old.log"}
	old.ProductRevision = "previous"
	other := old
	other.Context = ctx
	other.Procedure, other.Observation = "review.md#unrelated", "unrelated.log"
	evidence.Results = append(evidence.Results, reply, old, other)
	text := publish()
	require(text, "Matching observation · pass · replacement", "Other recorded observation · pass · previous", "Other recorded observation · pass · replacement")
	if strings.Count(text, missing) != 1 || strings.Index(text, missing) < strings.Index(text, "Original reservation") {
		t.Fatal(text)
	}

	results := []verification.Result{}
	for _, outcome := range []string{"pass", "fail", "inconclusive"} {
		result := old
		result.Context, result.Outcome, result.Observation = ctx, outcome, outcome+".log"
		results = append(results, result)
	}
	for range 2 {
		evidence.Results = append([]verification.Result{reply}, results...)
		text = publish()
		if strings.Contains(text, missing) || strings.Count(text, "Matching observation ·") != 4 {
			t.Fatal(text)
		}
		for _, result := range results {
			require(text, "Matching observation · "+result.Outcome+" · replacement · confirmed first · [Observation](<../../../../"+result.Observation+">) · specification v2")
		}
		results[0], results[2] = results[2], results[0]
	}
	evidence.Selection.SpecificationRevision = ""
	evidence.Results[1].SpecificationRevision = "v1"
	if text = publish(); strings.Count(text, "Matching observation ·") != 4 {
		t.Fatal(text)
	}
	evidence.Results[0].Subject = "unknown.md"
	data, err := json.Marshal(evidence)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "verification-results.json", string(data))
	if code, _, _ := invoke("build"); code == 0 || read(page) != text {
		t.Fatal("unknown subject replaced the last valid publication")
	}
}
