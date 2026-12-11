package verification

import (
	"fmt"

	"github.com/dotspec-md/dotspec/internal/model"
)

// Assessment retains competing observations in the producer's order.
// A missing observation is a gap for one procedure, never a verdict.
type Assessment struct {
	Selection Context
	Subjects  map[string][]Procedure
}
type Procedure struct {
	URI            string
	DeclarationIDs []string
	Missing        bool
	Observations   []Observation
}
type Observation struct {
	Result
	Matching bool
}

// Assess does not read files or execute checks. An observation names the
// declaring subject as well as the procedure, since subjects may share one.
func Assess(spec *model.Specification, root string, evidence Evidence) (Assessment, error) {
	subjects, err := spec.VerificationSubjects(root)
	if err != nil {
		return Assessment{}, err
	}
	return assess(subjects, spec.WholeProject(root), evidence)
}

func assess(subjects []model.VerificationSubject, complete bool, evidence Evidence) (Assessment, error) {
	a := Assessment{Selection: evidence.Selection, Subjects: make(map[string][]Procedure)}
	runs := make(map[string][]Result)
	for _, obs := range evidence.Results {
		runs[obs.Subject] = append(runs[obs.Subject], obs)
	}
	for _, subject := range subjects {
		observations := runs[subject.Address]
		if len(subject.Procedures) > 0 || len(observations) > 0 {
			a.Subjects[subject.ID] = compare(subject, observations, a.Selection)
		}
		delete(runs, subject.Address)
	}
	if complete && len(runs) > 0 {
		for i, obs := range evidence.Results {
			if _, unknown := runs[obs.Subject]; unknown {
				return Assessment{}, fmt.Errorf("%s: results[%d]: unknown verification subject %q", File, i, obs.Subject)
			}
		}
	}
	return a, nil
}

func compare(subject model.VerificationSubject, runs []Result, selection Context) []Procedure {
	var checks []Procedure
	positions := map[string]int{}
	ensure := func(uri string) *Procedure {
		if i, ok := positions[uri]; ok {
			return &checks[i]
		}
		positions[uri] = len(checks)
		checks = append(checks, Procedure{URI: uri})
		return &checks[len(checks)-1]
	}
	declare := func(uri, id string) {
		p := ensure(uri)
		p.DeclarationIDs = append(p.DeclarationIDs, id)
		p.Missing = selection.ProductRevision != ""
	}
	for _, d := range subject.Procedures {
		declare(d.Target, d.ID)
	}
	// A native suite acts as its own procedure only when a run names it.
	if _, already := positions[subject.Native]; subject.Native != "" && !already {
		for _, run := range runs {
			if run.Procedure == subject.Native {
				declare(subject.Native, subject.ID)
				break
			}
		}
	}
	for _, run := range runs {
		p := ensure(run.Procedure)
		matching := len(p.DeclarationIDs) > 0 && selection.Matches(run.Context)
		p.Observations = append(p.Observations, Observation{Result: run, Matching: matching})
		if matching {
			p.Missing = false
		}
	}
	return checks
}
