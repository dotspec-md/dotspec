package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/cli"
	"github.com/dotspec-md/dotspec/internal/concept"
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/job"
	"github.com/dotspec-md/dotspec/internal/qualitymodel"
	"github.com/dotspec-md/dotspec/internal/requirement"
	"github.com/dotspec-md/dotspec/internal/rule"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/dotspec-md/dotspec/internal/system"
	"github.com/dotspec-md/dotspec/internal/usecase"
)

const formatHeading = "\n## Format reference\n"

type formatPage struct {
	name        string
	frontmatter func() []string
}

// Each entry uses the same typed declaration that reads the author's Markdown.
var formatPages = map[string]formatPage{
	string(system.Form):          {"systems", system.Form.FrontmatterFields},
	string(system.ComponentForm): {"components", system.ComponentForm.FrontmatterFields},
	string(system.DomainForm):    {"domains", system.DomainForm.FrontmatterFields},
	string(system.FeatureForm):   {"features", system.FeatureForm.FrontmatterFields},
	string(system.AttributeForm): {"system-quality-attributes", system.AttributeForm.FrontmatterFields},
	string(job.Form):             {"jobs-to-be-done", job.Form.FrontmatterFields},
	string(concept.Form):         {"concepts", concept.Form.FrontmatterFields},
	string(rule.Form):            {"rules", rule.Form.FrontmatterFields},
	string(usecase.Form):         {"use-cases", usecase.Form.FrontmatterFields},
	string(requirement.Form):     {"requirements", requirement.Form.FrontmatterFields},
	string(qualitymodel.Form):    {"quality-models", qualitymodel.Form.FrontmatterFields},
}

func formatReferences() (pages []generatedFile, err error) {
	temp, err := os.MkdirTemp("", "dotspec-formats-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	root, err := filepath.EvalSymlinks(temp)
	if err != nil {
		return nil, err
	}
	_, parent, err := system.InitProject(root, "Parent", "parent")
	if err != nil {
		return nil, err
	}
	for _, kind := range speckinds.All() {
		form, ok := formatPages[kind.Layout.Kind]
		if !ok {
			return nil, fmt.Errorf("no format reference page for %s", kind.Layout.Kind)
		}
		table, err := draftReference(root, parent, kind, form.frontmatter())
		if err != nil {
			return nil, fmt.Errorf("%s format reference: %w", kind.Layout.Kind, err)
		}
		page := handbookDir + "specifications/" + form.name + ".md"
		source, err := os.ReadFile(page)
		if err != nil {
			return nil, err
		}
		before, previous, found := strings.Cut(string(source), formatHeading)
		if !found {
			return nil, fmt.Errorf("missing format reference heading in %s", page)
		}
		body := before + formatHeading + "\n" + table
		if _, after, found := strings.Cut(previous, "\n## "); found {
			body += "\n## " + after
		}
		pages = append(pages, generatedFile{page, body})
	}
	return pages, nil
}

func draftReference(root, parent string, kind check.Type, frontmatter []string) (string, error) {
	const slug = "reference-example"
	dir := root
	args := []string{"new", kind.Layout.Kind, slug}
	placeholder := "<slug>"
	if kind.Layout.NamedSubject {
		dir = filepath.Join(root, kind.Layout.Kind)
		if err := os.Mkdir(dir, 0755); err != nil {
			return "", err
		}
		args = append(args, "--part-of", parent)
		placeholder = "<name-slug>"
	} else if kind.Layout.Kind == "quality-attribute" {
		placeholder = "<id>"
	}
	var output bytes.Buffer
	if code := cli.Run(append([]string{"-C", dir}, args...), &output, &output); code != 0 {
		return "", fmt.Errorf("create draft: %s", output.String())
	}
	paths, err := specfile.Discover(dir, kind.Layout.Match)
	if err != nil {
		return "", err
	}
	if len(paths) != 1 {
		return "", fmt.Errorf("expected one new %s draft, found %v", kind.Layout.Kind, paths)
	}
	source, err := os.ReadFile(paths[0])
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, paths[0])
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("draft path %s is outside its owner", rel)
	}
	filePattern := strings.ReplaceAll(filepath.ToSlash(rel), slug, placeholder)
	draft, err := specfile.NewMarkdown(source).Outline(kind.Layout.Kind)
	if err != nil {
		return "", err
	}
	typ := specfile.AuthoredType(kind.Layout.Kind)
	// Distinguish starter prompts from parser requirements. Try omitting each
	// starter section, then verify a document with just the required ones.
	header := "---\ntype: " + typ + "\n---\n# " + draft.Name + "\n"
	parse := func(body string) error {
		if err := os.WriteFile(paths[0], []byte(body), 0600); err != nil {
			return err
		}
		_, err := kind.References(&specfile.SourceSet{}, paths[0])
		return err
	}
	var starter, required, additional []string
	minimum := header
	for _, s := range draft.Sections {
		starter = append(starter, s.Title)
		body := string(draft.Source[:s.Start]) + string(draft.Source[s.End:])
		if err := parse("---\ntype: " + typ + "\n---\n" + body); err != nil {
			var finding *diagnostic.Diagnostic
			if !errors.As(err, &finding) {
				return "", err
			}
			required = append(required, s.Title)
			minimum += string(draft.Source[s.Start:s.End])
		}
	}
	if err := parse(minimum); err != nil {
		return "", fmt.Errorf("minimum documented format: %w", err)
	}
	for _, title := range specfile.SectionHeadings(specfile.DocumentRootClass(kind.Layout.Kind)) {
		if kind.Layout.Kind == "component" && !system.ComponentAllowsHeading(title) {
			continue
		}
		if !slices.Contains(starter, title) {
			additional = append(additional, title)
		}
	}
	optional := slices.DeleteFunc(frontmatter, func(key string) bool { return key == "type" })
	var out strings.Builder
	out.WriteString("| Part | Format |\n| --- | --- |\n")
	fmt.Fprintf(&out, "| Default file path | `%s` |\n", filePattern)
	fmt.Fprintf(&out, "| Required frontmatter | `type: %s` |\n", typ)
	fmt.Fprintf(&out, "| Optional frontmatter keys | %s |\n", codeList(optional))
	out.WriteString("| Title | One nonempty level-one heading before the sections |\n")
	fmt.Fprintf(&out, "| Level-two headings from `dotspec new %s` | %s |\n", kind.Layout.Kind, codeList(starter))
	if len(additional) > 0 {
		fmt.Fprintf(&out, "| Other recognized level-two headings | %s |\n", codeList(additional))
	}
	if len(required) > 0 {
		fmt.Fprintf(&out, "| Required for parsing | %s |\n", codeList(required))
		out.WriteByte('\n')
	} else {
		out.WriteString("\nAll level-two headings are optional for parsing. ")
	}
	out.WriteString("Run `dotspec check` for advice about missing content.\n")
	return out.String(), nil
}

func codeList(items []string) string {
	var spans []string
	for _, item := range items {
		spans = append(spans, "`"+item+"`")
	}
	return strings.Join(spans, ", ")
}
