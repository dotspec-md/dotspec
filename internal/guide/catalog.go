// Package guide resolves topics and reads documentation bundled with the CLI.
package guide

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/docs"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

// A Topic groups destinations in editorial order. The first is the starting
// point for a contributor who has just created a draft of this type.
type Topic struct {
	Name             string `json:"topic"`
	AuthoringSection string `json:"authoring_section"`
	Title            string
	Description      string
	Synonyms         []string
	Pages            []Destination
}

// Rules map stable diagnostic IDs to heading fragments within this page.
// An empty fragment uses the destination as written, including its own fragment.
type Destination struct {
	Page  string
	Rules map[string]string
}

func (d Destination) ID() string { return pageID(d.Page) }

func pageID(source string) string {
	file, anchor, section := strings.Cut(source, "#")
	if strings.HasPrefix(file, docs.Root+"/") {
		file = strings.TrimSuffix(strings.TrimPrefix(file, docs.Root+"/"), ".md")
	}
	if section {
		return file + "#" + anchor
	}
	return file
}

func (d Destination) Form() string {
	switch {
	case strings.HasPrefix(d.Page, docs.Root+"/specifications/"):
		return "Specification"
	case strings.HasPrefix(d.Page, docs.Root+"/explanations/"):
		return "Explanation"
	case strings.HasPrefix(d.Page, docs.Root+"/guides/"):
		return "How-to"
	case strings.HasPrefix(d.Page, "examples/"), strings.HasPrefix(d.Page, "specs/"):
		return "Example"
	case strings.HasPrefix(d.Page, "docs/reference/"), strings.HasPrefix(d.Page, "model/"), strings.HasPrefix(d.Page, qualityModels+"/"):
		return "Reference"
	default:
		return "Handbook"
	}
}

type catalog struct {
	ordered []Topic
	topics  map[string]Topic
	names   map[string]string
	rules   map[string]string
}

var handbook = loadCatalog()

func loadCatalog() catalog {
	data, err := docs.Files.ReadFile("cli-handbook/topics.json")
	if err != nil {
		panic(err)
	}
	var entries []Topic
	if err := json.Unmarshal(data, &entries); err != nil {
		panic(err)
	}
	data, err = docs.DiagnosticFiles.ReadFile("reference/diagnostics.json")
	if err != nil {
		panic(err)
	}
	var references []Destination
	if err := json.Unmarshal(data, &references); err != nil {
		panic(err)
	}
	c, err := indexTopics(entries, references...)
	if err != nil {
		panic(err)
	}
	return c
}

func indexTopics(entries []Topic, references ...Destination) (catalog, error) {
	c := catalog{ordered: entries, topics: map[string]Topic{}, names: map[string]string{}, rules: map[string]string{}}
	used := make(map[string]bool)
	// Pages can be shared across topics, but a topic or rule must never
	// intercept the command printed for a page.
	for _, topic := range entries {
		for _, page := range topic.Pages {
			used[strings.ToLower(page.ID())] = true
		}
	}
	for _, t := range entries {
		if t.Name == "" || t.Title == "" || t.Description == "" || len(t.Pages) == 0 {
			return c, fmt.Errorf("incomplete documentation topic %q", t.Name)
		}
		for _, name := range append([]string{t.Name}, t.Synonyms...) {
			key := strings.ToLower(name)
			if key == "" || used[key] {
				return c, fmt.Errorf("invalid or duplicate documentation lookup %q", name)
			}
			used[key] = true
			c.names[key] = t.Name
		}
		c.topics[t.Name] = t
		references = append(references, t.Pages...)
	}
	for _, d := range references {
		for rule, fragment := range d.Rules {
			key := strings.ToLower(rule)
			if key == "" || used[key] {
				return c, fmt.Errorf("duplicate documentation lookup %q", rule)
			}
			used[key] = true
			target := d.Page
			if fragment != "" {
				file, _, _ := strings.Cut(target, "#")
				target = file + "#" + fragment
			}
			c.rules[rule] = target
		}
	}
	return c, nil
}

func Topics() []Topic {
	return slices.Clone(handbook.ordered)
}

// TopicGroup is a section of the printed handbook index.
type TopicGroup struct {
	Title  string
	Topics []Topic
}

// TopicGroups preserves the editorial order of tasks and references around
// the block of authoring topics, whose reading order comes from the model.
func TopicGroups() []TopicGroup {
	var tasks TopicGroup
	more := TopicGroup{Title: "More resources"}
	section := &tasks
	for _, topic := range handbook.ordered {
		if topic.AuthoringSection != "" {
			section = &more
			continue
		}
		section.Topics = append(section.Topics, topic)
	}
	groups := append([]TopicGroup{tasks}, AuthoringTopics()...)
	if len(more.Topics) > 0 {
		groups = append(groups, more)
	}
	return groups
}

// AuthoringTopics returns the handbook page for each type in model order.
func AuthoringTopics() []TopicGroup {
	var groups []TopicGroup
	for _, group := range specfile.SpecificationGroups() {
		section := TopicGroup{Title: group.Title}
		for _, kind := range group.Kinds() {
			section.Topics = append(section.Topics, handbook.topics[kind])
		}
		groups = append(groups, section)
	}
	return groups
}

func HasRule(rule string) bool { return handbook.rules[rule] != "" }

func StartingPage(topic string) string {
	t := handbook.topics[topic]
	id := t.Pages[0].ID()
	if t.AuthoringSection != "" {
		return id + "#" + t.AuthoringSection
	}
	return id
}

// PageTitle uses the authored heading for both whole pages and section links.
func (d Destination) PageTitle() (string, error) {
	data, err := readDestination(d.Page)
	if err != nil {
		return "", err
	}
	return headingTitle(data, d.Page), nil
}
