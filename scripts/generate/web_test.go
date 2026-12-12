package main

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/guide"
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
	var tabs []string
	for _, tab := range tree.Navigation.Tabs {
		tabs = append(tabs, tab.Tab)
		read(tab.Tab, tab.Groups)
	}
	if !slices.Equal(tabs, []string{"Documentation", "Handbook", "CLI", "Reference"}) {
		t.Errorf("unexpected tabs %v", tabs)
	}
	want := []string{"Context", "Functionality", "Requirements", "Design"}
	for path, expected := range map[string][]string{
		"Documentation/Get started":       {"get-started/overview", "get-started/first-requirement", "get-started/install"},
		"Handbook":                        {"Authoring handbook", "Context", "Functionality", "Requirements", "Design", "Other sources"},
		"Handbook/Context":                {"specifications/systems", "specifications/domains", "specifications/jobs-to-be-done", "specifications/rules"},
		"Handbook/Functionality":          {"specifications/features", "specifications/use-cases"},
		"Handbook/Requirements":           {"specifications/requirements", "specifications/system-quality-attributes", "specifications/quality-models"},
		"Handbook/Design":                 {"specifications/concepts", "specifications/components"},
		"Documentation/Worked examples":   {"guides/booking-desk-tour", "guides/todo-tour", "guides/trace-a-feature", "guides/change-a-business-rule", "examples/restart", "guides/dotspec-tour"},
		"CLI/Commands/CLI reference/new":  want,
		"CLI/Commands/CLI reference/list": want,
	} {
		if !slices.Equal(children[path], expected) {
			t.Errorf("%s contains %v, want %v", path, children[path], expected)
		}
	}
	if guides := children["Documentation/Define requirements"]; len(guides) == 0 || guides[0] != "get-started/write-a-requirement" {
		t.Errorf("expected the project guide first in Define requirements, got %v", guides)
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

func TestGuideComponents(t *testing.T) {
	t.Chdir("../..")
	for route, ids := range map[string][]string{
		"get-started/first-requirement":   {"install-the-cli", "create-the-example", "change-the-requirement"},
		"get-started/write-a-requirement": {"create-the-system", "add-a-requirement", "read-what-you-built", "fix-a-stale-report"},
	} {
		data, err := os.ReadFile("mintlify/" + route + ".mdx")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, match := range regexp.MustCompile(`<Step [^>]*id="([^"]+)"`).FindAllSubmatch(data, -1) {
			got = append(got, string(match[1]))
		}
		if !slices.Equal(got, ids) {
			t.Errorf("%s step anchors = %v, want %v", route, got, ids)
		}
	}
	issues, err := os.ReadFile("mintlify/guides/resolve-errors.mdx")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(issues), "<AccordionGroup>") || strings.Count(string(issues), "<Accordion ") < 2 {
		t.Error("expected a group of troubleshooting choices")
	}
	requests, err := os.ReadFile(handbookDir + "guides/work-with-coding-agents.md")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("mintlify/guides/work-with-coding-agents.mdx")
	if err != nil {
		t.Fatal(err)
	}
	quotes := regexp.MustCompile(`(?m)^> (.+)$`).FindAllSubmatch(requests, -1)
	if len(quotes) != 2 || strings.Count(string(page), "<Prompt ") != len(quotes) {
		t.Fatal("expected a copyable prompt for each of the two agent requests")
	}
	for _, quote := range quotes {
		if !strings.Contains(string(page), ">"+string(quote[1])+"</Prompt>") {
			t.Errorf("prompt differs from handbook request %q", quote[1])
		}
	}
}

func TestWorkedExamples(t *testing.T) {
	t.Chdir("../..")
	read := func(t *testing.T, file string) string {
		t.Helper()
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, group := range guide.AuthoringTopics() {
		for _, topic := range group.Topics {
			t.Run(topic.Name, func(t *testing.T) {
				e, err := readExample(topic.Name)
				if err != nil {
					t.Fatal(err)
				}
				full := strings.TrimSpace(read(t, e.source))
				page := topic.Pages[0]
				for file, prefix := range map[string]string{
					page.Page:                        "../../../",
					"mintlify/" + page.ID() + ".mdx": githubSource,
				} {
					body := read(t, file)
					_, section, found := strings.Cut(body, "## Worked example\n")
					lead, snippet, fence := strings.Cut(section, "```markdown "+path.Base(e.source)+" wrap\n")
					snippet, links, closed := strings.Cut(snippet, "\n```")
					if !found || !fence || !closed || snippet == "" || !strings.HasPrefix(full, snippet) {
						t.Fatalf("%s: expected Markdown copied from %s", file, e.source)
					}
					if (snippet != full) != strings.Contains(lead, "excerpt") {
						t.Errorf("%s: excerpt label does not match displayed source", file)
					}
					links, _, _ = strings.Cut(links, "\n## ")
					if !strings.Contains(links, prefix+e.source) || !strings.Contains(links, prefix+e.report) {
						t.Errorf("%s: missing source or report link", file)
					}
				}
			})
		}
	}

	home := read(t, "mintlify/snippets/feature-example.mdx")
	feature := read(t, "examples/todo/specs/features/find.feature.spec.md")
	if !strings.Contains(read(t, "mintlify/index.mdx"), "<FeatureExample />") ||
		!strings.Contains(home, feature) || !strings.Contains(home, `<Tab title="Generated report">`) ||
		!strings.Contains(home, githubSource+"examples/todo/specification/use-cases/") {
		t.Error("homepage must pair the complete feature with its linked report")
	}
}
