package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

// kind adds only command syntax and presentation to a built-in definition.
type kind struct {
	speckinds.Definition
	operand, about, listShort string
	examples                  []string
	flags                     func(*cobra.Command)
	tree                      func([]speckinds.Entry) string
}

func kinds() []kind {
	var kinds []kind
	for _, def := range speckinds.Definitions() {
		k := kind{Definition: def, operand: "<slug>", examples: []string{def.Layout.SlugExample}}
		switch def.Layout.Kind {
		case "system":
			k.operand = "<name>"
			k.about = "The <name> becomes the heading, and the filename is derived from it. --part-of names the parent system, relative to the working directory; a project's root system comes from dotspec init."
			k.examples = []string{"Billing -C internal --part-of ../specs/new-system.system.spec.md"}
			k.flags = partOfFlag("parent system source file, relative to the working directory")
			k.tree = systemTree
			k.listShort = "List systems by directory"
		case "component":
			k.operand = "<name>"
			k.about = "The <name> becomes the heading, and the filename is derived from it. --part-of names the parent system or component, relative to the working directory; Part of is never inferred from the file's location."
			k.examples = []string{"Intake -C internal --part-of ../specs/new-system.system.spec.md"}
			k.flags = partOfFlag("parent system or component source file, relative to the working directory")
			k.tree = componentTree
			k.listShort = "List components by Part of"
		case "use-case":
			k.examples = []string{def.Layout.SlugExample, "review-change --template expanded"}
			k.flags = func(cmd *cobra.Command) {
				stringFlag(cmd.Flags(), "template", "", "brief|expanded", "brief", "writing prompts: brief or expanded (same document format)")
			}
		case "requirement":
			k.flags = func(cmd *cobra.Command) {
				stringFlag(cmd.Flags(), "attribute", "", "<id>", "", "classify the requirement by this quality attribute of its governing system")
			}
		case "quality-attribute":
			k.operand = "<id>..."
			k.about = "Each <id> becomes the attribute's ID and slug in the nearest enclosing system. Without --from, each attribute starts with a blank definition in specs/quality/<id>/. With --from, the definition is copied from the model's term and cited, and the term's missing parents are adopted too; parents the system already declares are reused. --dry-run previews the decisions and new file contents without writing."
			k.examples = []string{"recoverability --from iso-25010-2023 --dry-run"}
			k.flags = func(cmd *cobra.Command) {
				stringFlag(cmd.Flags(), "from", "", "<model>", "", "copy from a bundled model, local model slug, or model source path")
				cmd.Flags().Bool("dry-run", false, "preview the decisions and new file contents without writing")
			}
		case "quality-model":
			k.about = "With --from, the new model starts as a copy of a bundled model."
			k.examples = []string{def.Layout.SlugExample, "team-quality --from iso-25010-2023"}
			k.flags = func(cmd *cobra.Command) {
				stringFlag(cmd.Flags(), "from", "", "<model>", "", "start from a copy of this bundled model")
			}
		}
		kinds = append(kinds, k)
	}
	return kinds
}

func partOfFlag(usage string) func(*cobra.Command) {
	return func(cmd *cobra.Command) {
		stringFlag(cmd.Flags(), "part-of", "", "<path>", "", usage)
		_ = cmd.MarkFlagRequired("part-of")
	}
}

// systemTree nests each system under its enclosing system's directory.
func systemTree(entries []speckinds.Entry) string {
	children := map[string][]speckinds.Entry{}
	for _, e := range entries {
		parent := ""
		if e.System != nil {
			parent = e.System.Path
		}
		children[parent] = append(children[parent], e)
	}
	var out strings.Builder
	out.WriteString("Systems by directory\n")
	writeBranches(&out, children, "", "")
	return out.String()
}

// componentTree nests each component under the parent its Part of link names,
// beneath the governing system.
func componentTree(entries []speckinds.Entry) string {
	children := map[string][]speckinds.Entry{}
	var roots []*speckinds.SystemRef
	seen := map[string]bool{}
	for _, e := range entries {
		children[e.PartOf] = append(children[e.PartOf], e)
		if !seen[e.System.Path] {
			seen[e.System.Path] = true
			roots = append(roots, e.System)
		}
	}
	var out strings.Builder
	out.WriteString("Components by Part of\n")
	for _, root := range roots {
		fmt.Fprintf(&out, "\n%s  (%s)\n", root.Name, specfile.CallerPath(root.Path))
		writeBranches(&out, children, root.Path, "")
	}
	return out.String()
}

func writeBranches(out *strings.Builder, children map[string][]speckinds.Entry, parent, prefix string) {
	nodes := children[parent]
	for i, node := range nodes {
		branch, next := "├── ", "│   "
		if i == len(nodes)-1 {
			branch, next = "└── ", "    "
		}
		fmt.Fprintf(out, "%s%s%s  (%s)\n", prefix, branch, node.Name, specfile.CallerPath(node.Path))
		writeBranches(out, children, node.Path, prefix+next)
	}
}
