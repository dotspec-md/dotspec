package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/dotspec-md/dotspec/docs"
	"github.com/dotspec-md/dotspec/internal/guide"
	"github.com/dotspec-md/dotspec/internal/model"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

const handbookDir = "docs/cli-handbook/"
const handbookIndex = handbookDir + "README.md"
const githubSource = "https://github.com/dotspec-md/dotspec/blob/main/"
const generatedMarker = " by mise run generate. */}"

// Each example project's generated specification becomes a sidebar group of the same name.
var exampleProjects = []struct{ dir, slug, group string }{
	{"examples/booking-desk", "booking-desk", "Booking desk specification"},
	{"examples/todo", "todo", "To-do specification"},
	{".", "dotspec", "dotspec specification"},
}

// The model orders independently authored types. The additional report
// families below place inline subjects beside the type that defines them.
var inlineFamilies = map[string][]string{
	"System":    {"Goal", "SystemStakeholderRole", "Assumption"},
	"Concept":   {"ConceptUse", "Synchronization"},
	"Component": {"Interface"},
}

var exampleFamilies = map[string]struct{ index, label string }{
	"System":                 {"systems", "Systems"},
	"Goal":                   {"goals", "Goals"},
	"SystemStakeholderRole":  {"stakeholders", "Stakeholders"},
	"Assumption":             {"assumptions", "Assumptions"},
	"Domain":                 {"domains", "Domains"},
	"Job":                    {"jobs", "Jobs"},
	"Rule":                   {"rules", "Rules"},
	"Feature":                {"features", "Features"},
	"UseCase":                {"use-cases", "Use cases"},
	"Requirement":            {"requirements", "Individual requirements"},
	"SystemQualityAttribute": {"quality", "Quality attributes"},
	"QualityModel":           {"quality-models", "Quality models"},
	"Concept":                {"concepts", "Concepts"},
	"ConceptUse":             {"concept-uses", "Concept uses"},
	"Synchronization":        {"synchronizations", "Synchronizations"},
	"Component":              {"components", "Components"},
	"Interface":              {"interfaces", "Interfaces"},
}

// A Markdown document republished as a web page.
type webDoc struct {
	file, route, title, body string
	reportType               string
	report                   bool
	// Heading anchors as GitHub renders them, mapped to the site's anchor ("" when it has none).
	anchors map[string]string
}

type webSite struct {
	docs   []*webDoc
	byFile map[string]*webDoc
}

// overrides supplies content generated in this run, so pages never lag their source by one run.
func webPages(commands *cobra.Command, overrides map[string]string) ([]generatedFile, error) {
	site, err := loadWebSite(overrides)
	if err != nil {
		return nil, err
	}
	tag, err := publicInstallerTag()
	if err != nil {
		return nil, err
	}
	var pages []generatedFile
	for _, doc := range site.docs {
		body, err := site.rewriteLinks(doc.file, []byte(doc.body))
		if err != nil {
			return nil, fmt.Errorf("publish %s: %w", doc.file, err)
		}
		switch doc.route {
		case "handbook":
			body = "This website follows the main branch. Run `dotspec docs` for the topics and reading commands available in your installed version.\n\n" + strings.TrimSpace(body)
		case "get-started/first-requirement":
			body = fmt.Sprintf(`import InstallAlpha from "/snippets/install-alpha.mdx";

## Install dotspec %s

Copy the block for your terminal. The installer prints the version when it is ready.

<InstallAlpha />

[Other install methods](/get-started/install) · [Preview the finished report](/examples/booking-desk/requirements/prevent-a-second-reservation)

%s`, strings.TrimPrefix(tag, "v"), strings.TrimSpace(body))
		case "troubleshooting/spec-stale":
			body += "\n\n[See an actual failure and successful recheck](/cli/check#check-an-edited-project)."
		}
		if doc.report {
			body = decorateReport(body)
		}
		if doc.file == restartReport {
			body += "\n\n[Run the restart acceptance test](/examples/restart#run-the-two-checks).\n"
		}
		pages = append(pages, webPage(doc.route, doc.title, doc.file, body))
	}
	walkthrough, err := checkWalkthrough()
	if err != nil {
		return nil, err
	}
	var visit func(*cobra.Command) any
	visit = func(cmd *cobra.Command) any {
		route := commandRoute(cmd)
		var body strings.Builder
		menu := writeCommandBody(&body, cmd, true)
		switch route {
		case "cli/check":
			body.WriteString(walkthrough)
		case "cli/build":
			body.WriteString("[Repair a stale specification](/troubleshooting/spec-stale).\n")
		}
		if cmd.HasParent() {
			body.WriteString("See [global flags](/cli/overview) for options available to every command.\n")
		}
		var children []any
		if len(menu) > 0 {
			for _, group := range menu {
				var routes []any
				for _, child := range group.commands {
					routes = append(routes, visit(child))
				}
				children = append(children, map[string]any{"group": group.title, "pages": routes})
			}
		} else {
			for _, child := range cmd.Commands() {
				if child.Hidden {
					continue
				}
				if len(children) == 0 {
					body.WriteString("\n## Choose a command\n\n")
				}
				fmt.Fprintf(&body, "- [%s](/%s) — %s\n", child.CommandPath(), commandRoute(child), child.Short)
				children = append(children, visit(child))
			}
		}
		pages = append(pages, webPage(route, cmd.CommandPath(), "Cobra command tree", body.String()))
		if len(children) == 0 {
			return route
		}
		label := cmd.Name()
		if !cmd.HasParent() {
			label = "CLI reference"
		}
		return map[string]any{"group": label, "root": route, "pages": children}
	}
	cli := visit(commands).(map[string]any)
	cli["expanded"] = false
	groups := map[string]any{"CLI reference": cli}
	for _, project := range exampleProjects {
		group, err := site.exampleGroup(project.slug, project.group)
		if err != nil {
			return nil, err
		}
		groups[project.group] = group
	}
	config, err := navigationConfig(groups, handbookGroups())
	if err != nil {
		return nil, err
	}
	return append(pages, config), nil
}

func loadWebSite(overrides map[string]string) (*webSite, error) {
	site := &webSite{byFile: map[string]*webDoc{}}
	add := func(file, route string, report bool) error {
		var data []byte
		if content, ok := overrides[file]; ok {
			data = []byte(content)
		} else {
			var err error
			if data, err = os.ReadFile(file); err != nil {
				return err
			}
		}
		data = specfile.Normalize(data)
		doc := &webDoc{file: file, route: route, report: report, anchors: siteAnchors(file, data)}
		text := string(data)
		if front, rest, ok := strings.Cut(text, "\n---\n"); ok && strings.HasPrefix(front, "---\n") {
			if report {
				var meta struct{ Type string }
				if err := yaml.Unmarshal([]byte(front), &meta); err != nil {
					return fmt.Errorf("read report type in %s: %w", file, err)
				}
				doc.reportType = meta.Type
			}
			text = rest
		}
		// Reports open with a breadcrumb; the sidebar already places the page.
		if !strings.HasPrefix(text, "# ") {
			_, after, ok := strings.Cut(text, "\n# ")
			if !ok {
				return fmt.Errorf("missing title in %s", file)
			}
			text = "# " + after
		}
		title, body, _ := strings.Cut(strings.TrimPrefix(text, "# "), "\n")
		var lines []string
		for _, line := range strings.Split(body, "\n") {
			// MDX rejects HTML comments, and these only guide maintainers.
			if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->") {
				continue
			}
			lines = append(lines, line)
		}
		doc.title, doc.body = title, strings.Join(lines, "\n")
		for _, other := range site.docs {
			if other.route == route {
				return fmt.Errorf("%s and %s both publish to /%s", other.file, file, route)
			}
		}
		site.docs = append(site.docs, doc)
		site.byFile[file] = doc
		return nil
	}
	if err := add(handbookIndex, "handbook", false); err != nil {
		return nil, err
	}
	for _, folder := range []string{"guides", "explanations", "specifications"} {
		files, err := filepath.Glob(handbookDir + folder + "/*.md")
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			file = filepath.ToSlash(file)
			route := strings.TrimSuffix(strings.TrimPrefix(file, handbookDir), ".md")
			if presentation, ok := handbookWebPages[route]; ok {
				route = presentation.route
			}
			if err := add(file, route, false); err != nil {
				return nil, err
			}
		}
	}
	// Publish the same technical references as the installed handbook.
	references, err := fs.Glob(docs.DiagnosticFiles, "reference/*.md")
	if err != nil {
		return nil, err
	}
	for _, file := range references {
		if err := add("docs/"+file, strings.TrimSuffix(file, ".md"), false); err != nil {
			return nil, err
		}
	}
	for _, project := range exampleProjects {
		root := path.Join(project.dir, "specification")
		err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".md") {
				return err
			}
			file = filepath.ToSlash(file)
			rel := strings.TrimPrefix(file, root+"/")
			// "slug.kind.spec-report.md" publishes as "slug"; linked-source pages as "slug-sources".
			name, rest, _ := strings.Cut(path.Base(rel), ".")
			if strings.HasSuffix(rest, ".sources.md") {
				name += "-sources"
			}
			route := path.Join("examples", project.slug, path.Dir(rel), name)
			return add(file, route, true)
		})
		if err != nil {
			return nil, err
		}
	}
	return site, nil
}

func commandRoute(cmd *cobra.Command) string {
	if !cmd.HasParent() {
		return "cli/overview"
	}
	return "cli/" + strings.ReplaceAll(strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" "), " ", "-")
}

// These handbook pages have a dedicated place in the website navigation.
var handbookWebPages = map[string]struct{ route, label, description string }{
	"explanations/overview":                 {"get-started/overview", "What is dotspec?", "Write requirements with your code and follow them through implementation and review."},
	"guides/build-your-first-specification": {"get-started/first-requirement", "Build your first specification", "Change a booking requirement and confirm the generated report reflects the change."},
	"guides/write-a-booking-requirement":    {"get-started/write-a-requirement", "Start a project from scratch", "Create a project, define what happens to a second reservation request and check the report."},
	"guides/repair-a-stale-specification":   {"troubleshooting/spec-stale", "Repair outdated reports", "Rebuild a report after changing a specification and confirm CI will see the same result."},
	"guides/check-what-survives-a-restart":  {"examples/restart", "", "Follow two everyday errands from a durability requirement to the test that checks it."},
}

// Shorter sidebar labels for generated pages whose titles repeat their section.
var sidebarTitles = map[string]string{
	"handbook":                                 "Handbook index",
	"cli/overview":                             "Overview",
	"examples/restart":                         "Verify behavior across a restart",
	"reference/layout":                         "File formats and naming",
	"reference/inspection":                     "Diagnostics and output",
	"reference/generated-specification":        "Generated files",
	"reference/workspaces":                     "Workspace boundaries",
	"specifications/system-quality-attributes": "Quality attributes",
}

func webPage(route, title, source, body string) generatedFile {
	front := fmt.Sprintf("title: %q\n", title)
	if label, ok := sidebarTitles[route]; ok {
		front += fmt.Sprintf("sidebarTitle: %q\n", label)
	}
	if page, ok := handbookWebPages[strings.TrimSuffix(strings.TrimPrefix(source, handbookDir), ".md")]; ok {
		if page.label != "" {
			front += fmt.Sprintf("sidebarTitle: %q\n", page.label)
		}
		front += fmt.Sprintf("description: %q\n", page.description)
	}
	content := fmt.Sprintf("---\n%s---\n\n{/* Generated from %s%s\n\n%s\n", front, source, generatedMarker, strings.TrimSpace(body))
	return generatedFile{"mintlify/" + route + ".mdx", content}
}

// Change link destinations without touching examples, labels or heading anchors.
// The content parser resolves reference-style links and gives byte ranges even
// when a link contains an image.
func (s *webSite) rewriteLinks(source string, data []byte) (string, error) {
	type replacement struct {
		start, end int
		suffix     string
	}
	var replacements []replacement
	for _, node := range model.ParseContent(source, data).Nodes {
		kind := model.String(node, "node_kind")
		if kind != "link" && kind != "image" {
			continue
		}
		dest, err := url.Parse(model.String(node, "destination"))
		if err != nil {
			return "", err
		}
		if dest.IsAbs() || dest.Host != "" || dest.Path == "" {
			continue
		}
		file := path.Join(path.Dir(source), dest.Path)
		if _, err := os.Stat(file); err != nil {
			return "", err
		}
		// Authored sources, tests and models stay on GitHub, where readers see the files themselves.
		if doc := s.byFile[file]; doc != nil && kind == "link" {
			dest.Path = "/" + doc.route
			if anchor, ok := doc.anchors[dest.Fragment]; ok {
				dest.Fragment = anchor
			}
		} else {
			dest.Scheme, dest.Host, dest.Path = "https", "github.com", "/dotspec-md/dotspec/blob/main/"+file
		}
		span := model.Object(node["span"])
		start, end := model.Number(span["start"]), model.Number(span["end"])
		if kind == "image" {
			start++
		}
		bracket := specfile.LinkLabelEnd(data[:end], start)
		if bracket < 0 {
			return "", errors.New("missing link label")
		}
		suffix := "(" + specfile.FormatDestination(dest.String())
		if title := model.String(node, "title"); title != "" {
			suffix += " " + specfile.FormatTitle(title)
		}
		// A report that needs a checkout in the offline handbook is local on the site.
		if kind == "link" && s.byFile[file] != nil && strings.HasSuffix(string(data[start:bracket]), docs.CheckoutSuffix) {
			replacements = append(replacements, replacement{bracket - len(docs.CheckoutSuffix), bracket, ""})
		}
		replacements = append(replacements, replacement{bracket + 1, end, suffix + ")"})
	}
	slices.SortFunc(replacements, func(a, b replacement) int { return a.start - b.start })
	var out strings.Builder
	var offset int
	for _, repl := range replacements {
		out.Write(data[offset:repl.start])
		out.WriteString(repl.suffix)
		offset = repl.end
	}
	out.Write(data[offset:])
	return out.String(), nil
}

var duplicateAnchor = regexp.MustCompile(`^(.+)-([0-9]+)$`)

// GitHub numbers repeated headings x, x-1, x-2; Mintlify numbers them x, x-2,
// x-3 and gives h5 and h6 headings no anchor.
func siteAnchors(file string, data []byte) map[string]string {
	anchors := map[string]string{}
	seen := map[string]int{}
	parsed := model.ParseContent(file, data)
	rendered := specfile.RenderedHeadingIDs{}
	for _, fragment := range parsed.Fragments {
		anchor := model.String(fragment, "generated_anchor")
		node := parsed.NodeByID[model.String(fragment, "content_node")]
		if model.Number(node["heading_level"]) == 0 {
			continue
		}
		// Report links use visible text, even when a heading contains a link.
		title := model.String(node, "decoded_text")
		visible := rendered.Next(title)
		site := visible
		if match := duplicateAnchor.FindStringSubmatch(visible); match != nil && strconv.Itoa(seen[match[1]]) == match[2] {
			site = fmt.Sprintf("%s-%d", match[1], seen[match[1]]+1)
			seen[match[1]]++
		} else {
			seen[visible] = 1
		}
		// The role in a domain heading is separated by a middle dot.
		// GitHub drops it, while Mintlify keeps it in the heading ID.
		if strings.Contains(title, " · ") {
			site = strings.Replace(site, "--", "-·-", 1)
		}
		if level := model.Number(node["heading_level"]); level == 1 || level >= 5 {
			site = ""
		}
		anchors[anchor] = site
		anchors[visible] = site
	}
	return anchors
}

// Report sections that get their own styling on the site. Headings stay as
// written so their anchors keep working; only the section body is wrapped.
var reportPanels = map[string]string{
	"## Statement":              "spec-statement",
	"### Target":                "spec-target",
	"## Refines":                "spec-relation",
	"## Relies on":              "spec-relation",
	"## Supports":               "spec-relation",
	"## Derived from":           "spec-relation",
	"## Verification":           "spec-verification",
	"## Related specifications": "spec-related",
}

func decorateReport(body string) string {
	var out []string
	open, fenced := 0, false
	disclosure := false
	closePanel := func() {
		if open > 0 {
			for len(out) > 0 && out[len(out)-1] == "" {
				out = out[:len(out)-1]
			}
			out = append(out, "", "</div>", "")
			open = 0
		}
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fenced = !fenced
		}
		if !fenced {
			// Mintlify drops raw details elements. Convert the report's
			// collapsed navigation without touching fenced Markdown examples.
			if len(out) > 0 && out[len(out)-1] == "<details>" {
				switch line {
				case "<summary>On this page</summary>", "<summary>Browse specifications</summary>", "<summary>Browse quality attributes</summary>":
					title := strings.TrimSuffix(strings.TrimPrefix(line, "<summary>"), "</summary>")
					out[len(out)-1] = `<Accordion title="` + title + `">`
					disclosure = true
					continue
				}
			}
			if disclosure && line == "</details>" {
				out = append(out, "</Accordion>")
				disclosure = false
				continue
			}
			level := len(line) - len(strings.TrimLeft(line, "#"))
			heading := level > 0 && strings.HasPrefix(line[level:], " ")
			if (heading && level <= open) || line == "---" {
				closePanel()
			}
			if class, ok := reportPanels[line]; ok {
				out = append(out, line, "", `<div className="`+class+`">`)
				open = level
				continue
			}
		}
		out = append(out, line)
	}
	closePanel()
	return strings.Join(out, "\n")
}

func handbookGroups() []any {
	groups := []any{map[string]any{"group": "Authoring handbook", "pages": []string{"guides/choose-a-specification-type", "handbook"}}}
	for _, section := range guide.AuthoringTopics() {
		var pages []string
		for _, topic := range section.Topics {
			pages = append(pages, topic.Pages[0].ID())
		}
		groups = append(groups, map[string]any{"group": section.Title, "pages": pages})
	}
	return append(groups, map[string]any{"group": "Other sources", "pages": []string{"guides/catalog-a-specification"}})
}

// The system report opens the project. Each family with its own index uses
// that index as its landing page. Linked sources remain reachable by report links.
func (s *webSite) exampleGroup(project, label string) (any, error) {
	prefix := "examples/" + path.Base(project) + "/"
	root := ""
	reports := map[string][]*webDoc{}
	indexes := map[string]*webDoc{}
	for _, doc := range s.docs {
		rel, ok := strings.CutPrefix(doc.route, prefix)
		if !ok || strings.HasSuffix(doc.route, "-sources") {
			continue
		}
		folder, _, nested := strings.Cut(rel, "/")
		switch {
		case !nested && strings.HasSuffix(doc.file, ".system.spec-report.md"):
			root = doc.route
		case !nested:
			indexes[folder] = doc
		case strings.HasSuffix(doc.file, "report.md"):
			// A component's requirements live beneath its directory. Their
			// document type determines where readers find them in the sidebar.
			reports[doc.reportType] = append(reports[doc.reportType], doc)
		}
	}
	if root == "" {
		return nil, fmt.Errorf("missing system report in %s", project)
	}
	byTitle := func(a, b *webDoc) int { return strings.Compare(a.title, b.title) }
	var pages []any
	for _, group := range specfile.SpecificationGroups() {
		var children []any
		var requirementPages []string
		for _, rootClass := range group.Members {
			for _, class := range append([]string{rootClass}, inlineFamilies[rootClass]...) {
				family, ok := exampleFamilies[class]
				if !ok {
					return nil, fmt.Errorf("missing example sidebar label for %s", class)
				}
				typ := specfile.ReportType(class)
				docs, index := reports[typ], indexes[family.index]
				delete(reports, typ)
				delete(indexes, family.index)
				if len(docs) == 0 {
					if index != nil {
						children = append(children, index.route)
					}
					continue
				}
				slices.SortFunc(docs, byTitle)
				var routes []string
				for _, doc := range docs {
					routes = append(routes, doc.route)
				}
				item := map[string]any{"group": family.label, "pages": routes}
				if index != nil {
					item["root"] = index.route
				} else if class == "Requirement" {
					requirementPages = routes
				}
				children = append(children, item)
			}
		}
		if len(children) == 0 {
			continue
		}
		// A single requirements list needs no nested directory.
		if len(children) == 1 && len(requirementPages) > 0 {
			pages = append(pages, map[string]any{"group": group.Title, "pages": requirementPages})
			continue
		}
		pages = append(pages, map[string]any{"group": group.Title, "pages": children})
	}
	if len(reports) > 0 {
		return nil, fmt.Errorf("unclassified example report types in %s: %v", project, slices.Sorted(maps.Keys(reports)))
	}
	var extra []*webDoc
	for _, doc := range indexes {
		extra = append(extra, doc)
	}
	slices.SortFunc(extra, byTitle)
	for _, doc := range extra {
		pages = append(pages, doc.route)
	}
	return map[string]any{"group": label, "root": root, "pages": pages, "expanded": false}, nil
}

// Replace each generated group wherever the authored navigation places it.
func navigationConfig(groups map[string]any, handbook []any) (generatedFile, error) {
	const config = "mintlify/docs.json"
	data, err := os.ReadFile(config)
	if err != nil {
		return generatedFile{}, err
	}
	var site map[string]any
	if err = json.Unmarshal(data, &site); err != nil {
		return generatedFile{}, err
	}
	nav, ok := site["navigation"]
	if !ok {
		return generatedFile{}, errors.New("missing navigation in " + config)
	}
	found := map[string]bool{}
	var replace func(any) any
	replace = func(node any) any {
		switch value := node.(type) {
		case map[string]any:
			if value["tab"] == "Handbook" {
				value["groups"] = handbook
				found["Handbook"] = true
				return value
			}
			if name, ok := value["group"].(string); ok {
				if group, ok := groups[name]; ok {
					found[name] = true
					return group
				}
			}
			for key, child := range value {
				value[key] = replace(child)
			}
		case []any:
			for i, child := range value {
				value[i] = replace(child)
			}
		}
		return node
	}
	site["navigation"] = replace(nav)
	if !found["Handbook"] {
		return generatedFile{}, errors.New("missing Handbook tab in " + config)
	}
	for name := range groups {
		if !found[name] {
			return generatedFile{}, fmt.Errorf("missing %s navigation group in %s", name, config)
		}
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err = encoder.Encode(site); err != nil {
		return generatedFile{}, err
	}
	return generatedFile{config, out.String()}, nil
}

// Both install buttons on the public quickstart must install the displayed release.
func publicInstallerTag() (string, error) {
	data, err := os.ReadFile("mintlify/docs.json")
	if err != nil {
		return "", err
	}
	var config struct {
		Redirects []struct{ Source, Destination string }
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return "", err
	}
	tags := map[string]string{}
	for _, redirect := range config.Redirects {
		if redirect.Source != "/install.sh" && redirect.Source != "/install.ps1" {
			continue
		}
		const prefix = "https://raw.githubusercontent.com/dotspec-md/dotspec/"
		target, pinned := strings.CutPrefix(redirect.Destination, prefix)
		tag, file, ok := strings.Cut(target, "/")
		if !pinned || !ok || !strings.HasPrefix(tag, "v") || file != "install"+redirect.Source {
			return "", fmt.Errorf("expected a tagged installer URL for %s", redirect.Source)
		}
		tags[redirect.Source] = tag
	}
	if tags["/install.sh"] == "" || tags["/install.sh"] != tags["/install.ps1"] {
		return "", errors.New("the public installer redirects must select the same release")
	}
	return tags["/install.sh"], nil
}
