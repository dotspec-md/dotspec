package specdoc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/dotspec-md/dotspec/internal/verification"
	schema "github.com/dotspec-md/dotspec/model"
)

func TestNativeSpecificationCategories(t *testing.T) {
	root := t.TempDir()
	write := func(file, data string) {
		t.Helper()
		dest := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("dotspec.yaml", "name: project\n")
	var catalog struct{ Enums map[string][]string }
	if err := json.Unmarshal(schema.CatalogJSON, &catalog); err != nil {
		t.Fatal(err)
	}
	categories := catalog.Enums["SpecificationCategory"]
	owners := []struct{ kind, name, file, body, report string }{
		{"system", "Project", "specs/project.system.spec.md", "## Purpose\n\nTrack orders.", "specification/systems/project/project.system.spec-report.md"},
		{"component", "Service", "app/specs/service.component.spec.md", "## Part of\n\n[Project](../../specs/project.system.spec.md).\n\n## Contracts\n\nThe service receives orders.", "specification/systems/project/components/service/service.component.spec-report.md"},
		{"feature", "Orders", "app/specs/features/orders.feature.spec.md", "## Purpose\n\nRecord an order.", "specification/systems/project/components/service/features/orders.feature.spec-report.md"},
	}
	for _, owner := range owners {
		var source strings.Builder
		fmt.Fprintf(&source, "---\ntype: %s-spec\nspecifications:\n", owner.kind)
		for _, category := range categories {
			fmt.Fprintf(&source, "  - name: %s %s\n    defines: %s\n    source: https://example.org/%s/%s\n", owner.name, category, category, owner.kind, category)
		}
		if owner.kind == "feature" {
			// The category heading already occupies #contracts.
			source.WriteString("  - name: Contracts\n    defines: contracts\n    source: https://example.org/forms\n")
		}
		fmt.Fprintf(&source, "---\n# %s\n\n%s\n", owner.name, owner.body)
		write(owner.file, source.String())
	}
	result, err := model.Export(root, speckinds.All()...)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("invalid fixture: %v", result.Snapshot.Diagnostics)
	}
	plan, err := Generate(model.NewSpecification(result.Snapshot), verification.Assessment{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Write(root, plan); err != nil {
		t.Fatal(err)
	}
	for i, owner := range owners {
		page := plan.Pages[owner.report]
		if page == nil {
			t.Fatalf("missing %s", owner.report)
		}
		if strings.Contains(page.Markdown, `<a id="specification.`) || strings.Contains(page.Markdown, `<a id="category.`) {
			t.Fatalf("visible HTML anchor in %s", owner.report)
		}
		if i < 2 {
			_, nav, _ := strings.Cut(page.Markdown, "<summary>On this page</summary>")
			nav, _, _ = strings.Cut(nav, "</details>")
			for _, part := range []string{"**Context**", "[Jobs]", "[Rules]", "**Functionality**", "[Features]", "[Use cases]", "**Requirements**", "[Requirements]", "[Quality Attributes]", "**Design**", "[Concepts]", "[Architecture]", "[Contracts]"} {
				rest, after, found := strings.Cut(nav, part)
				if !found || strings.Contains(rest, "**") || strings.Contains(after, part) {
					t.Fatalf("%s: expected %q once in order in %s", owner.report, part, nav)
				}
				nav = after
			}
		}
		parsed := parseGenerated([]byte(page.Markdown))
		if strings.Count(page.Markdown, " Linked\n") != len(categories) {
			t.Fatalf("%s must show one Linked heading for each populated category", owner.report)
		}
		for _, category := range categories {
			section := category
			if i < 2 && category == "systems" {
				section = "subsystems"
			}
			dest := "https://example.org/" + owner.kind + "/" + category
			anchor := strings.ToLower(owner.name) + "-" + category
			indexFile := strings.Replace(owner.report, ".spec-report.md", ".sources.md", 1)
			index := parseGenerated([]byte(plan.Pages[indexFile].Markdown))
			if strings.Contains(page.Markdown, "## Verification") || !parsed.sectionLinks[section][dest] || !index.sectionLinks[anchor][dest] || parsed.links[dest] != 1 {
				t.Errorf("%s: expected one native link under %s at #%s", owner.report, section, anchor)
			}
			for _, child := range owners[i+1:] {
				target := relative(owner.report, strings.Replace(child.report, ".spec-report.md", ".sources.md", 1)+"#"+strings.ToLower(child.name)+"-"+category)
				if !parsed.sectionLinks[section][target] || parsed.links[target] != 1 {
					t.Errorf("%s: expected one directory entry in %s leading to %s", owner.report, section, target)
				}
			}
		}
	}
	// Swap only the plain bullets. Their destinations and verification headings
	// still exist, but neither category lists its declared member.
	feature := owners[2].report
	page := plan.Pages[feature]
	if !parseGenerated([]byte(plan.Pages[strings.Replace(feature, ".spec-report.md", ".sources.md", 1)].Markdown)).sectionLinks["contracts"]["https://example.org/forms"] {
		t.Fatal("declaration index must identify the governing source")
	}
	jobs := "- [Orders jobs](<https://example.org/feature/jobs>)"
	contracts := "- [Orders contracts](<https://example.org/feature/contracts>)"
	swapped := strings.NewReplacer(jobs, contracts, contracts, jobs).Replace(page.Markdown)
	var findings []string
	checkPage(feature, page, parseGenerated([]byte(swapped)), func(rule, message string) { findings = append(findings, rule) })
	if !slices.Contains(findings, "spec.membership") {
		t.Fatalf("misplaced declaration: %v", findings)
	}
}
