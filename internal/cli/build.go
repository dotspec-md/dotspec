package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

func newBuildCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "build", Short: "Build the generated specification",
		Long:    "Generate the enclosing project's report under specification/ and print its entry point. By default, update the specification link in the project's agent instructions. Set build.agent_instruction_files to [] in dotspec.yaml to opt out. Source errors prevent all writes. " + findingsExit + "\n\nLearn more: dotspec docs docs/reference/inspection.md#check-the-generated-requirements-specification",
		Example: "dotspec build", Args: operands(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			result, err := project.Publish(".")
			if err != nil {
				return err
			}
			if result.EntryPoint == "" {
				report := result.Report
				// The lead line states the build's outcome, so the report
				// does not repeat the generated specification's state.
				report.GeneratedSpec = ""
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Specification not written: %s.\n\n", count(report.Summary.Errors, "source error", "source errors")); err != nil {
					return &exitError{code: 2, err: err}
				}
				return emitCheckReport(cmd.OutOrStdout(), report, false)
			}
			changes := result.Changes
			var out strings.Builder
			for _, note := range changes.Advice {
				fmt.Fprintln(&out, note.Error())
			}
			for _, path := range changes.Written {
				fmt.Fprintf(&out, "Wrote %s\n", path)
			}
			for _, path := range changes.Removed {
				fmt.Fprintf(&out, "Removed %s\n", path)
			}
			fmt.Fprintf(&out, "Built %s (%d written, %d removed).\n", specfile.CallerPath(result.EntryPoint), len(changes.Written), len(changes.Removed))
			_, err = io.WriteString(cmd.OutOrStdout(), out.String())
			return err
		},
	}
	return cmd
}
