package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	qualityapply "github.com/dotspec-md/dotspec/internal/qualitymodel/apply"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/dotspec-md/dotspec/internal/speckinds"
)

type createdResult struct {
	SchemaVersion int    `json:"schema_version"`
	Path          string `json:"path"`
}

func newNewCommand() *cobra.Command {
	root := kindGroup("new", "Create a specification draft of one kind",
		"Create a specification draft of one kind below the working directory and report its path with the authoring guide to read next. "+
			"New never overwrites: when the target already exists, it changes nothing and exits 2.")
	for _, k := range kinds() {
		cmd := &cobra.Command{Use: k.Layout.Kind + " " + k.operand, Short: "Create a " + k.Layout.Kind + " specification",
			Long: newLong(k), Args: operands(1, 1)}
		for _, example := range k.examples {
			cmd.Example = strings.TrimPrefix(cmd.Example+"\ndotspec new "+k.Layout.Kind+" "+example, "\n")
		}
		if k.flags != nil {
			k.flags(cmd)
		}
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			dir, err := project.Working.Directory("")
			if err != nil {
				return err
			}
			if k.Layout.Kind == "quality-attribute" {
				return adoptQualityAttributes(cmd, dir, args)
			}
			options := speckinds.DraftOptions{PartOf: flagValue(cmd, "part-of"), Template: flagValue(cmd, "template"), Attribute: flagValue(cmd, "attribute"), From: flagValue(cmd, "from")}
			if cmd.Flags().Changed("attribute") && options.Attribute == "" {
				return usageError(cmd, "--attribute requires a quality attribute ID")
			}
			if cmd.Flags().Changed("from") && options.From == "" {
				return usageError(cmd, "--from requires a bundled model")
			}
			target, err := k.Create(dir, args[0], options)
			if err != nil {
				return err
			}
			return writeCreated(cmd.OutOrStdout(), jsonOutput(cmd), target, k)
		}
		if k.Layout.Kind == "quality-attribute" {
			cmd.Args = operands(1, -1)
		}
		addJSON(cmd)
		root.AddCommand(cmd)
	}
	return root
}

func newLong(k kind) string {
	about := k.about
	if about == "" {
		about = fmt.Sprintf("Writes specs/%s/%s%s below the working directory.", k.Layout.Collection, k.operand, k.Layout.Suffix)
	}
	return k.Description + ". " + about + "\n\nLearn more: dotspec docs " + k.Layout.Kind
}

// kindGroup is new or list: a verb whose subcommands are the kinds. Invoked
// without a kind, it names the kinds it accepts.
func kindGroup(verb, short, long string) *cobra.Command {
	var list strings.Builder
	list.WriteString("Kinds:")
	for _, group := range speckinds.AuthoringGroups() {
		fmt.Fprintf(&list, "\n\n%s", group.Title)
		for _, def := range group.Definitions {
			fmt.Fprintf(&list, "\n  %-19s %s\n  %-19s dotspec docs %s", def.Layout.Kind, def.Description, "", def.Layout.Kind)
		}
	}
	return &cobra.Command{Use: verb + " <kind>", Short: short, Long: long + "\n\n" + list.String(),
		Args: subcommands,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return fmt.Errorf("%w\n\n%s", usageError(cmd, "missing <kind>"), list.String())
		}}
}

// writeCreated reports a created specification; guidance and the authoring
// guide follow the created path in text.
func writeCreated(out io.Writer, asJSON bool, target string, k kind) error {
	if asJSON {
		return writeJSON(out, createdResult{schemaVersion, target})
	}
	guidance := ""
	if k.Guidance != "" {
		guidance = k.Guidance + "\n"
	}
	_, err := fmt.Fprintf(out, "Created %s\n%sAuthoring guide: %s\n", specfile.CallerPath(target), guidance, authoringPage(k.Layout.Kind))
	return err
}

// adoptQualityAttributes adds attributes to the nearest enclosing system,
// blank or copied from a quality model.
func adoptQualityAttributes(cmd *cobra.Command, dir string, ids []string) error {
	from := flagValue(cmd, "from")
	if cmd.Flags().Changed("from") && from == "" {
		return usageError(cmd, "--from requires a model ID or path")
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	result, err := project.AdoptAttributes(dir, from, qualityapply.Options{Attributes: ids, DryRun: dryRun, Revision: citationRevision()})
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if jsonOutput(cmd) {
		return writeJSON(out, struct {
			SchemaVersion int `json:"schema_version"`
			qualityapply.Result
		}{schemaVersion, result})
	}
	var text strings.Builder
	for _, entry := range result.Entries {
		label := "Created"
		if dryRun {
			label = "Would create"
		}
		if entry.Decision == "reuse" {
			label = "Reused parent"
		}
		fmt.Fprintf(&text, "%s %s — %s\n", label, entry.ID, specfile.CallerPath(entry.Path))
		if dryRun && entry.Content != "" {
			fmt.Fprintln(&text, entry.Content)
		}
	}
	if !dryRun {
		noun := "attributes"
		if len(result.Added) == 1 {
			noun = "attribute"
		}
		fmt.Fprintf(&text, "Added %d %s to %s.\nAuthoring guide: %s\n", len(result.Added), noun, specfile.CallerPath(result.Target), authoringPage("quality-attribute"))
	}
	_, err = io.WriteString(out, text.String())
	return err
}
