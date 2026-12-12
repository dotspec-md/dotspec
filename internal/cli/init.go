package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

type initResult struct {
	SchemaVersion     int               `json:"schema_version"`
	Project           string            `json:"project"`
	Manifest          string            `json:"manifest"`
	System            string            `json:"system"`
	EnclosingProject  *specfile.Project `json:"enclosing_project"`
	AgentInstructions string            `json:"agent_instructions"`
}

func newInitCommand() *cobra.Command {
	var skipInstructions bool
	cmd := &cobra.Command{
		Use: "init <system-name>", Short: "Start a specification project",
		Long: "Write dotspec.yaml and a root system draft in the working directory. The system name sets the heading and determines the filename and default project name. " +
			"If the manifest exists or the project would include an existing system, dotspec exits 2 and writes nothing. A new project inside another project stops the parent from scanning this directory.\n\n" +
			"By default, create or append guidance in AGENTS.md so future contributors can find the specification. Review and edit it freely. Later builds leave it alone.\n\nLearn more: dotspec docs adoption",
		Example: "dotspec init \"Booking desk\"", Args: operands(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName, _ := cmd.Flags().GetString("name")
			if cmd.Flags().Changed("name") && projectName == "" {
				return usageError(cmd, "--name requires a project name")
			}
			created, err := project.Start(".", args[0], projectName)
			if err != nil {
				return err
			}
			name, manifest, root, enclosing := created.Name, created.Manifest, created.System, created.Enclosing
			instructions := "skipped"
			if !skipInstructions {
				instructions = "review"
				if created.AddAgentInstructions() {
					instructions = "added"
				}
			}
			if jsonOutput(cmd) {
				return writeJSON(cmd.OutOrStdout(), initResult{schemaVersion, name, manifest, root, enclosing, instructions})
			}
			var out strings.Builder
			fmt.Fprintf(&out, "Created %s for project %s\nCreated %s\n", specfile.CallerPath(manifest), name, specfile.CallerPath(root))
			switch instructions {
			case "added":
				out.WriteString("Added specification guidance to AGENTS.md\n")
			case "review":
				out.WriteString("Review AGENTS.md and add a link to the system report if needed.\n")
			}
			if enclosing != nil {
				fmt.Fprintf(&out, "This project is nested in project %s (%s). Checks and builds of %s no longer include this directory.\n", enclosing.Name, specfile.CallerPath(enclosing.Manifest()), enclosing.Name)
			}
			fmt.Fprintf(&out, "Describe the system's purpose and scope, then run dotspec build and dotspec check.\nAuthoring guide: %s\nExisting project? Run dotspec docs adoption.\n", authoringPage("system"))
			_, err = fmt.Fprint(cmd.OutOrStdout(), out.String())
			return err
		},
	}
	cmd.Flags().String("name", "", "write `<project>` to dotspec.yaml instead of the system name's slug")
	cmd.Flags().BoolVar(&skipInstructions, "no-agent-instructions", false, "skip AGENTS.md when the project has its own guidance policy")
	addJSON(cmd)
	return cmd
}
