package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	qualityapply "github.com/dotspec-md/dotspec/internal/qualitymodel/apply"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

type createdResult struct {
	SchemaVersion int    `json:"schema_version"`
	Path          string `json:"path"`
}

func newNewCommand() *cobra.Command {
	return kindGroup("new", "Create a specification draft",
		"Create a draft under the working directory. Quality attributes belong to its governing system. "+
			"If the target already exists, dotspec exits 2 and leaves it unchanged.", newKindCommand)
}

func newKindCommand(k kind) *cobra.Command {
	cmd := &cobra.Command{Use: k.Layout.Kind + " " + k.operand, Short: k.Description,
		Long: newLong(k), Args: operands(1, 1)}
	cmd.Example = "dotspec new " + k.Layout.Kind + " " + k.example
	var partOf string
	if k.parent != "" {
		cmd.Flags().StringVar(&partOf, "part-of", "", "required parent "+k.parent+" source `<path>` relative to the working directory")
		_ = cmd.MarkFlagRequired("part-of")
		cmd.Args = cobra.MatchAll(cmd.Args, func(cmd *cobra.Command, _ []string) error {
			if partOf == "" {
				return usageError(cmd, "missing --part-of <path>")
			}
			return nil
		})
	}
	if k.Layout.Kind == "quality-attribute" {
		cmd.Args = operands(1, -1)
		cmd.Flags().String("from", "", "copy from a bundled or local `<model>` by slug or a local model by path")
		cmd.Flags().Bool("dry-run", false, "preview the decisions and new file contents without writing")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		dir, err := project.Working.Directory("")
		if err != nil {
			return err
		}
		if k.Layout.Kind == "quality-attribute" {
			return adoptQualityAttributes(cmd, dir, args)
		}
		target, err := k.Create(dir, args[0], partOf)
		if err != nil {
			return err
		}
		return writeCreated(cmd.OutOrStdout(), jsonOutput(cmd), target, k.Layout.Kind)
	}
	return cmd
}

func newLong(k kind) string {
	about := k.about
	if about == "" {
		about = fmt.Sprintf("Writes specs/%s/%s%s below the working directory.", k.Layout.Collection, k.operand, k.Layout.Suffix)
	}
	return k.Description + "\n\n" + about + "\n\nLearn more: dotspec docs " + k.Layout.Kind
}

func writeCreated(out io.Writer, asJSON bool, target, kind string) error {
	if asJSON {
		return writeJSON(out, createdResult{schemaVersion, target})
	}
	_, err := fmt.Fprintf(out, "Created %s\nAuthoring guide: %s\n", specfile.CallerPath(target), authoringPage(kind))
	return err
}

// adoptQualityAttributes adds attributes to the system that governs the working directory,
// blank or copied from a quality model.
func adoptQualityAttributes(cmd *cobra.Command, dir string, ids []string) error {
	from, _ := cmd.Flags().GetString("from")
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
		fmt.Fprintf(&text, "Added %s to %s.\nAuthoring guide: %s\n", count(len(result.Added), "attribute", "attributes"), specfile.CallerPath(result.Target), authoringPage("quality-attribute"))
	}
	_, err = io.WriteString(out, text.String())
	return err
}
