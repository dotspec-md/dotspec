package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestSiteAnchorsForLinkedAndRepeatedHeadings(t *testing.T) {
	anchors := siteAnchors("system.md", []byte(`# System

### [Daily planning](<domain.md>) · Core

## Verification

## Verification

##### Notes
`))
	for source, want := range map[string]string{
		"system":               "",
		"daily-planning--core": "daily-planning-·-core",
		"verification":         "verification",
		"verification-1":       "verification-2",
		"notes":                "",
	} {
		if got, ok := anchors[source]; !ok || got != want {
			t.Errorf("anchor %q maps to %q (present %v), want %q", source, got, ok, want)
		}
	}
}

// A guide can build successfully yet be unreachable from the authored navigation.
func TestPublishedReadingPaths(t *testing.T) {
	t.Chdir("../..")
	site, err := loadWebSite(nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("mintlify/docs.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ Navigation json.RawMessage }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	nav := string(config.Navigation)
	for _, doc := range site.docs {
		// Report details and indexes are reached via their project’s system page.
		if doc.report && !strings.HasSuffix(doc.file, ".system.spec-report.md") {
			continue
		}
		if !strings.Contains(nav, `"`+doc.route+`"`) {
			t.Errorf("%s has no navigation entry for /%s", doc.file, doc.route)
		}
	}
	home, err := os.ReadFile("mintlify/index.mdx")
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range regexp.MustCompile(`(?:href="|\]\()/([^"#)]+)`).FindAllSubmatch(home, -1) {
		if _, err := os.Stat("mintlify/" + string(link[1]) + ".mdx"); err != nil {
			t.Errorf("homepage link /%s: %v", link[1], err)
		}
	}
}

func TestPublishedSpecificationGroups(t *testing.T) {
	t.Chdir("../..")
	raw, err := os.ReadFile("mintlify/docs.json")
	if err != nil {
		t.Fatal(err)
	}
	// Walk the actual sidebar. Page strings are leaf routes, groups are objects.
	var tree struct {
		Navigation struct {
			Tabs []struct {
				Tab    string
				Groups []any
			}
		}
	}
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	children := map[string][]string{}
	var read func(string, []any)
	read = func(parent string, nodes []any) {
		for _, node := range nodes {
			switch n := node.(type) {
			case map[string]any:
				title := n["group"].(string)
				children[parent] = append(children[parent], title)
				read(parent+"/"+title, n["pages"].([]any))
			case string:
				children[parent] = append(children[parent], n)
			}
		}
	}
	for _, tab := range tree.Navigation.Tabs {
		read(tab.Tab, tab.Groups)
	}
	want := []string{"Context", "Functionality", "Requirements", "Design"}
	for path, expected := range map[string][]string{
		"Documentation/Get started": {"get-started/overview", "get-started/first-requirement", "get-started/install"},
		"Handbook":                  {"Authoring handbook", "Context", "Functionality", "Requirements", "Design", "Other sources"},
		"Handbook/Context":          {"specifications/systems", "specifications/domains", "specifications/jobs-to-be-done", "specifications/rules"},
		"Handbook/Functionality":    {"specifications/features", "specifications/use-cases"},
		"Handbook/Requirements":     {"specifications/requirements", "specifications/system-quality-attributes", "specifications/quality-models"},
		"Handbook/Design":           {"specifications/concepts", "specifications/components"},
		"Examples/Booking desk/Booking desk specification": {"Requirements", "examples/booking-desk/specifications"},
		"Examples/To-do/To-do specification":               {"Context", "Functionality", "Requirements", "Design", "examples/todo/specifications"},
		"Examples/To-do/To-do specification/Requirements":  {"Individual requirements", "Quality attributes", "Quality models"},
		"Examples/dotspec/dotspec specification":           {"Context", "Functionality", "Requirements", "Design", "examples/dotspec/glossary", "examples/dotspec/specifications"},
		"CLI/Commands/CLI reference/new":                   want,
		"CLI/Commands/CLI reference/list":                  want,
	} {
		if !slices.Equal(children[path], expected) {
			t.Errorf("%s contains %v, want %v", path, children[path], expected)
		}
	}
	if guides := children["Documentation/Define requirements"]; len(guides) == 0 || guides[0] != "get-started/write-a-requirement" {
		t.Errorf("expected the project guide first in Define requirements, got %v", guides)
	}
	const requirements = "Examples/To-do/To-do specification/Requirements/Individual requirements"
	const components = "Examples/To-do/To-do specification/Design/Components"
	const nested = "examples/todo/components/daily-planner/requirements/offer-each-candidate-once"
	if !slices.Contains(children[requirements], nested) || slices.Contains(children[components], nested) {
		t.Errorf("the component-owned requirement %s is filed under the wrong type", nested)
	}
	for _, verb := range []string{"list", "new"} {
		page, err := os.ReadFile("mintlify/cli/" + verb + ".mdx")
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range want {
			for _, route := range children["CLI/Commands/CLI reference/"+verb+"/"+group] {
				if !strings.Contains(string(page), "(/"+route+")") {
					t.Errorf("%s page has no link to %s", verb, route)
				}
			}
		}
	}
}

func TestReportNavigationOnWeb(t *testing.T) {
	panel := "<details>\n<summary>On this page</summary>\n\n**Context**\\\n[Purpose](<#purpose>)\n\n</details>"
	code := "~~~md\n" + panel + "\n~~~"
	got := decorateReport(panel + "\n\n" + code)
	want := "<Accordion title=\"On this page\">\n\n**Context**\\\n[Purpose](<#purpose>)\n\n</Accordion>\n\n" + code
	if got != want {
		t.Errorf("web report navigation: %s", got)
	}
}
