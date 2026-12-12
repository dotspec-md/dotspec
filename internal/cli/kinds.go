package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

// kind adds only command syntax and presentation to a built-in definition.
type kind struct {
	speckinds.Definition
	operand, about, listShort string
	example, parent           string
	tree                      func([]project.Entry) string
}

func commandKind(def speckinds.Definition) kind {
	k := kind{Definition: def, operand: "<slug>", example: def.Layout.SlugExample}
	switch def.Layout.Kind {
	case "system":
		k.operand = "<name>"
		k.about = "Create a subsystem under the system named by --part-of. The heading and filename come from <name>. Use dotspec init for the root system."
		k.example = "Billing -C internal --part-of ../specs/new-system.system.spec.md"
		k.parent = "system"
		k.tree = systemTree
		k.listShort = "List systems by Part of"
	case "component":
		k.operand = "<name>"
		k.about = "Use --part-of to specify the parent system or component explicitly. The heading and filename come from <name>."
		k.example = "Intake -C internal --part-of ../specs/new-system.system.spec.md"
		k.parent = "system or component"
		k.tree = componentTree
		k.listShort = "List components by Part of"
	case "domain":
		k.listShort = "List project domains"
	case "quality-attribute":
		k.operand = "<id>..."
		k.about = "Create a definition in specs/quality/<id>/ for each ID in the system that governs the working directory. Without --from, start with a blank definition. With --from, copy and cite the selected terms, add missing parents and reuse existing ones. Preview the decisions and file contents with --dry-run."
		k.example = "recoverability --from iso-25010-2023 --dry-run"
	}
	return k
}

// Both verbs expose the same kinds and groups in help and the generated reference.
func kindGroup(verb, short, long string, command func(kind) *cobra.Command) *cobra.Command {
	root := &cobra.Command{
		Use: verb + " <kind>", Short: short, Long: long + "\n\nRun dotspec docs <kind> for authoring guidance.",
		Args: subcommands,
		RunE: func(cmd *cobra.Command, _ []string) error { return usageError(cmd, "missing <kind>") },
	}
	for _, group := range speckinds.AuthoringGroups() {
		root.AddGroup(&cobra.Group{ID: group.Title, Title: group.Title})
		for _, def := range group.Definitions {
			cmd := command(commandKind(def))
			cmd.GroupID = group.Title
			addJSON(cmd)
			root.AddCommand(cmd)
		}
	}
	return root
}

// systemTree follows declared parents within the selected project.
func systemTree(entries []project.Entry) string {
	children := map[string][]project.Entry{}
	for _, e := range entries {
		parent := ""
		if e.System != nil {
			parent = e.System.Path
		}
		children[parent] = append(children[parent], e)
	}
	var out strings.Builder
	out.WriteString("Systems by Part of\n")
	writeBranches(&out, children, "", "")
	return out.String()
}

// componentTree nests each component under the parent its Part of link names,
// beneath the governing system.
func componentTree(entries []project.Entry) string {
	children := map[string][]project.Entry{}
	var roots []*project.SystemRef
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

func writeBranches(out *strings.Builder, children map[string][]project.Entry, parent, prefix string) {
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
