package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/upgrade"
)

// Homebrew sets this at build time. The npm launcher uses the release binary.
var distribution string

func newUpgradeCommand() *cobra.Command {
	var preview bool
	cmd := &cobra.Command{
		Use: "upgrade", Short: "Update the standalone CLI or show how to update this installation",
		Long: "Update the running standalone CLI and its embedded handbook to the release offered by the public installers. Preview the change with --dry-run. For other installations, follow the instructions for the original installation method. Project files and PATH stay unchanged.\n\nLearn more: dotspec docs operations",
		Args: operands(0, 0), Example: "dotspec upgrade --dry-run",
		RunE: func(cmd *cobra.Command, _ []string) error {
			v, method := version, distribution
			switch {
			case os.Getenv("DOTSPEC_NPM") == "1":
				method = "npm"
			case method == "" && version == "dev":
				method = "development"
				if b := readBuild(); b.module != "" && !b.dirty && b.revision == "" {
					v, method = strings.TrimPrefix(b.module, "v"), "go"
				}
			}
			r, err := upgrade.Run(cmd.Context(), v, method, preview)
			if err != nil {
				return err
			}
			if jsonOutput(cmd) {
				return writeJSON(cmd.OutOrStdout(), struct {
					SchemaVersion int `json:"schema_version"`
					upgrade.Result
				}{schemaVersion, r})
			}
			var out strings.Builder
			switch r.Status {
			case "external":
				fmt.Fprintf(&out, "dotspec %s\n%s\n", r.Current, r.Guidance)
			case "current":
				fmt.Fprintf(&out, "Already running the current release (%s).\n", r.Current)
			case "ahead":
				fmt.Fprintf(&out, "Installed dotspec %s is newer than the public release (%s).\n", r.Current, *r.Target)
			case "available":
				fmt.Fprintf(&out, "Would upgrade dotspec from %s to %s.\n", r.Current, *r.Target)
			case "upgraded":
				fmt.Fprintf(&out, "Upgraded dotspec from %s to %s.\n", r.Current, *r.Target)
			}
			fmt.Fprintln(&out, "Executable:", r.Executable)
			if r.ReleaseNotes != "" {
				fmt.Fprintln(&out, "Release notes:", r.ReleaseNotes)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), out.String())
			return err
		},
	}
	cmd.Flags().BoolVar(&preview, "dry-run", false, "preview the upgrade or show installation guidance without writing files")
	addJSON(cmd)
	return cmd
}
