// Package verification compares supplied observations with declared checks.
package verification

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Evidence is an optional project-side interchange document. The
// selection describes the report being requested, independently of individual runs.
type Evidence struct {
	Selection Context  `json:"selection"`
	Results   []Result `json:"results"`
}
type Context struct {
	ProductRevision       string `json:"product_revision"`
	Conditions            string `json:"conditions"`
	SpecificationRevision string `json:"specification_revision,omitempty"`
}
type Result struct {
	Context
	Subject     string `json:"subject"`
	Procedure   string `json:"procedure"`
	Outcome     string `json:"outcome"`
	Observation string `json:"observation"`
}

const File = "verification-results.json"

// Read reads the optional observation source independently
// of the specification snapshot. A missing file is an empty evidence set.
func Read(root string) (Evidence, error) {
	path := filepath.Join(root, File)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Evidence{}, nil
	}
	if err != nil {
		return Evidence{}, err
	}
	evidence, err := Parse(data)
	if err != nil {
		return evidence, fmt.Errorf("%s: %w", path, err)
	}
	return evidence, nil
}

func (c Context) Matches(observed Context) bool {
	return c.ProductRevision != "" && c.ProductRevision == observed.ProductRevision &&
		c.Conditions != "" && c.Conditions == observed.Conditions &&
		(c.SpecificationRevision == "" || c.SpecificationRevision == observed.SpecificationRevision)
}

func Parse(input []byte) (Evidence, error) {
	var evidence Evidence
	d := json.NewDecoder(bytes.NewReader(input))
	d.DisallowUnknownFields()
	if err := d.Decode(&evidence); err != nil {
		return evidence, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return evidence, fmt.Errorf("expected one verification evidence document")
	}
	if strings.TrimSpace(evidence.Selection.ProductRevision) == "" || strings.TrimSpace(evidence.Selection.Conditions) == "" || evidence.Results == nil {
		return evidence, fmt.Errorf("supply selection.product_revision, selection.conditions and a results array")
	}
	for i, r := range evidence.Results {
		if r.Outcome != "pass" && r.Outcome != "fail" && r.Outcome != "inconclusive" {
			return evidence, fmt.Errorf("results[%d]: expected pass, fail or inconclusive", i)
		}
		for _, field := range []string{r.Subject, r.Procedure, r.Observation} {
			if u, err := url.Parse(field); err != nil || strings.TrimSpace(field) == "" || u.Opaque != "" || strings.ContainsAny(field, "\r\n<>") {
				return evidence, fmt.Errorf("results[%d]: invalid subject, procedure or observation locator %q", i, field)
			}
		}
	}
	return evidence, nil
}
