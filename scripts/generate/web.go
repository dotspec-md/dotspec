package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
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
)

const handbookDir = "docs/cli-handbook/"
const handbookIndex = handbookDir + "README.md"
const githubSource = "https://github.com/dotspec-md/dotspec/blob/main/"
const generatedMarker = " by mise run generate. */}"

// A Markdown document republished as a web page.
type webDoc struct {
	file, route, title, body string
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
		case "guides/work-with-coding-agents":
			body = agentPrompts(body)
		case "get-started/first-requirement":
			doc.title = "Quickstart"
			body = fmt.Sprintf(`import InstallAgent from "/snippets/install-agent.mdx";
import InstallAlpha from "/snippets/install-alpha.mdx";

## Install the CLI

<InstallAgent />

Or run the command for your platform.

<CodeGroup className="ds-installer">

<InstallAlpha />

</CodeGroup>

%s · [Install options](/get-started/install)

%s`, "`"+tag+"`", strings.TrimSpace(body))
			fallthrough
		case "get-started/write-a-requirement", "guides/resolve-errors":
			body, err = guideSections(doc, body)
			if err != nil {
				return nil, fmt.Errorf("publish %s: %w", doc.file, err)
			}
		case "troubleshooting/spec-stale":
			body += "\n\n[See an actual failure and successful recheck](/cli/check#check-an-edited-project)."
		}
		pages = append(pages, webPage(doc.route, doc.title, sidebarTitles[doc.route], doc.file, body))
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
		case "cli/docs":
			body.WriteString("[Browse the complete handbook](/handbook) for the latest topics on the main branch.\n\n")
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
		label := ""
		if cmd.Parent() == commands && len(children) == 0 {
			label = cmd.Name()
		}
		pages = append(pages, webPage(route, cmd.CommandPath(), label, "Cobra command tree", body.String()))
		if len(children) == 0 {
			return route
		}
		label = cmd.Name()
		if !cmd.HasParent() {
			label = "Command reference"
		}
		return map[string]any{"group": label, "root": route, "pages": children}
	}
	cli := visit(commands).(map[string]any)
	example, err := site.homeExample()
	if err != nil {
		return nil, err
	}
	pages = append(pages, example)
	config, err := navigationConfig(cli, tag)
	if err != nil {
		return nil, err
	}
	return append(pages, config), nil
}

func loadWebSite(overrides map[string]string) (*webSite, error) {
	site := &webSite{byFile: map[string]*webDoc{}}
	add := func(file, route string) error {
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
		doc := &webDoc{file: file, route: route, anchors: siteAnchors(file, data)}
		text := string(data)
		if front, rest, ok := strings.Cut(text, "\n---\n"); ok && strings.HasPrefix(front, "---\n") {
			text = rest
		}
		// The MDX page title comes from the first level-one heading.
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
	if err := add(handbookIndex, "handbook"); err != nil {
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
			if err := add(file, route); err != nil {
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
		if err := add("docs/"+file, strings.TrimSuffix(file, ".md")); err != nil {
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
	"explanations/overview":                 {"get-started/overview", "Overview", "Write requirements with your code and follow them through implementation and review."},
	"guides/build-your-first-specification": {"get-started/first-requirement", "", "Generate a specification and revise a booking requirement."},
	"guides/write-a-booking-requirement":    {"get-started/write-a-requirement", "", "Create a system, write a requirement and check the generated specification."},
	"guides/repair-a-stale-specification":   {"troubleshooting/spec-stale", "Repair outdated reports", "Rebuild a report after changing a specification and confirm CI will see the same result."},
	"guides/check-what-survives-a-restart":  {"examples/restart", "", "Follow two everyday errands from a durability requirement to the test that checks it."},
}

// Shorter sidebar labels for generated pages whose titles repeat their section.
var sidebarTitles = map[string]string{
	"guides/choose-a-specification-type":       "Choose a specification type",
	"examples/restart":                         "Verify behavior across a restart",
	"reference/layout":                         "File formats and naming",
	"reference/inspection":                     "Diagnostics and output",
	"reference/generated-specification":        "Generated files",
	"reference/workspaces":                     "Workspace boundaries",
	"specifications/system-quality-attributes": "Quality attributes",
}

func webPage(route, title, label, source, body string) generatedFile {
	front := fmt.Sprintf("title: %q\n", title)
	if label != "" {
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
		// Open sources, reports and tests in the repository with their original anchors.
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
		// The site links directly to files that require a checkout offline.
		if kind == "link" && strings.HasSuffix(string(data[start:bracket]), docs.CheckoutSuffix) {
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

// Use the handbook outline so headings inside example files stay in the example.
func guideSections(doc *webDoc, body string) (string, error) {
	title := "# " + doc.title + "\n"
	outline, err := specfile.NewMarkdown([]byte(title + body)).Outline("guide")
	if err != nil || len(outline.Sections) == 0 {
		return body, err
	}
	var out strings.Builder
	if intro := strings.TrimSpace(string(outline.Source[len(title):outline.Sections[0].Start])); intro != "" {
		out.WriteString(intro + "\n\n")
	}
	if doc.route == "guides/resolve-errors" {
		out.WriteString("<AccordionGroup>\n")
		for _, section := range outline.Sections {
			fmt.Fprintf(&out, "<Accordion title=\"%s\">\n\n%s\n\n</Accordion>\n",
				html.EscapeString(section.Title), outline.Body(section))
		}
		out.WriteString("</AccordionGroup>")
	} else {
		out.WriteString("<Steps titleSize=\"h2\">\n")
		for _, section := range outline.Sections {
			fmt.Fprintf(&out, "<Step title=\"%s\" id=\"%s\">\n\n%s\n\n</Step>\n",
				html.EscapeString(section.Title), section.Anchor, outline.Body(section))
		}
		out.WriteString("</Steps>")
	}
	return out.String(), nil
}

// In the coding agent guide each blockquote is a request to copy verbatim.
// The current Mintlify theme displays only the description of a Prompt.
func agentPrompts(body string) string {
	var out strings.Builder
	offset := 0
	for _, node := range model.ParseContent("guide.md", []byte(body)).Nodes {
		if model.String(node, "node_kind") != "block_quote" {
			continue
		}
		span := model.Object(node["span"])
		start, end := model.Number(span["start"]), model.Number(span["end"])
		if start < offset {
			continue
		}
		quote := strings.TrimSpace(body[start:end])
		prompt := strings.ReplaceAll(strings.TrimPrefix(quote, "> "), "\n> ", " ")
		out.WriteString(body[offset:start])
		fmt.Fprintf(&out, `<Visibility for="humans">
<Prompt description="%s">%s</Prompt>
</Visibility>

<Visibility for="agents">
%s
</Visibility>`, html.EscapeString(prompt), prompt, quote)
		offset = start + len(quote)
	}
	out.WriteString(body[offset:])
	return out.String()
}

func specificationTypeGroups() []any {
	groups := []any{map[string]any{"group": "Overview", "pages": []string{"guides/choose-a-specification-type"}}}
	for _, section := range guide.AuthoringTopics() {
		var pages []string
		for _, topic := range section.Topics {
			pages = append(pages, topic.Pages[0].ID())
		}
		groups = append(groups, map[string]any{"group": section.Title, "pages": pages})
	}
	return append(groups, map[string]any{"group": "Other sources", "pages": []string{"guides/catalog-a-specification"}})
}

// Keep the authored tab order and regenerate the type catalog and command tree.
func navigationConfig(cli map[string]any, tag string) (generatedFile, error) {
	const config = "mintlify/docs.json"
	data, err := os.ReadFile(config)
	if err != nil {
		return generatedFile{}, err
	}
	var site map[string]any
	if err = json.Unmarshal(data, &site); err != nil {
		return generatedFile{}, err
	}
	// Standalone upgrades follow the same promotion as a new installation.
	redirects, _ := site["redirects"].([]any)
	kept := redirects[:0]
	for _, item := range redirects {
		redirect, _ := item.(map[string]any)
		if redirect["source"] != "/cli-version" {
			kept = append(kept, item)
		}
	}
	site["redirects"] = append(kept, map[string]any{
		"source": "/cli-version", "permanent": false,
		"destination": "https://github.com/dotspec-md/dotspec/releases/download/" + tag + "/version.txt",
	})
	nav, _ := site["navigation"].(map[string]any)
	tabs, _ := nav["tabs"].([]any)
	var foundTypes, foundCommands bool
	for _, item := range tabs {
		tab, _ := item.(map[string]any)
		switch tab["tab"] {
		case "Specification types":
			tab["groups"] = specificationTypeGroups()
			foundTypes = true
		case "CLI":
			groups, _ := tab["groups"].([]any)
			for i, item := range groups {
				group, _ := item.(map[string]any)
				if group["group"] == cli["group"] {
					groups[i] = cli
					foundCommands = true
				}
			}
		}
	}
	if !foundTypes {
		return generatedFile{}, errors.New("missing Specification types tab in " + config)
	}
	if !foundCommands {
		return generatedFile{}, fmt.Errorf("missing %s navigation group in %s", cli["group"], config)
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
