package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

// listResult is the one list envelope every kind shares.
type listResult struct {
	SchemaVersion int               `json:"schema_version"`
	Entries       []speckinds.Entry `json:"entries"`
}

func newListCommand() *cobra.Command {
	root := kindGroup("list", "List the specifications of one kind",
		"List the specification files of one kind in the enclosing project, grouped by the system each belongs to. list system prints systems by directory, and list component prints components by their Part of links.")
	for _, k := range kinds() {
		short := k.listShort
		if short == "" {
			short = "List " + k.Plural + " by system"
		}
		cmd := &cobra.Command{Use: k.Layout.Kind, Short: short, Long: short + ". " + k.Description + ".\n\nLearn more: dotspec docs " + k.Layout.Kind,
			Example: "dotspec list " + k.Layout.Kind, Args: operands(0, 0),
			RunE: func(cmd *cobra.Command, _ []string) error {
				dir, err := project.Enclosing.Directory("")
				if err != nil {
					return err
				}
				entries, err := k.Members(dir)
				if err != nil {
					return err
				}
				return writeList(cmd.OutOrStdout(), jsonOutput(cmd), k, entries)
			}}
		addJSON(cmd)
		root.AddCommand(cmd)
	}
	return root
}

func writeList(out io.Writer, asJSON bool, k kind, entries []speckinds.Entry) error {
	if asJSON {
		return writeJSON(out, listResult{schemaVersion, entries})
	}
	if len(entries) == 0 {
		_, err := fmt.Fprintf(out, "No %s found in the enclosing project.\n", k.Plural)
		return err
	}
	if k.tree != nil {
		_, err := io.WriteString(out, k.tree(entries))
		return err
	}
	var text strings.Builder
	text.WriteString(strings.ToUpper(k.Plural[:1]) + k.Plural[1:] + "\n")
	for i, e := range entries {
		if i == 0 || !sameSystem(entries[i-1].System, e.System) {
			if e.System == nil {
				text.WriteString("\nNo associated system\n")
			} else {
				fmt.Fprintf(&text, "\nSystem: %s (%s)\n", e.System.Name, specfile.CallerPath(e.System.Path))
			}
		}
		fmt.Fprintf(&text, "  %s  (%s)\n", e.Name, specfile.CallerPath(e.Path))
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func sameSystem(a, b *speckinds.SystemRef) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Path == b.Path
}
