package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

func optionalPath(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// addChdir gives the root the global -C, --chdir. Every relative path,
// positional or flag, then resolves against that directory.
func addChdir(root *cobra.Command) {
	stringFlag(root.PersistentFlags(), "chdir", "C", "<dir>", "", "run as if dotspec was started in <dir>")
	_ = root.MarkPersistentFlagDirname("chdir")
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if err := requiredFlags(cmd); err != nil {
			return err
		}
		dir := flagValue(cmd, "chdir")
		if !cmd.Flags().Changed("chdir") {
			return nil
		}
		if dir == "" {
			return usageError(cmd, "--chdir requires a directory")
		}
		info, err := os.Stat(dir)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return fmt.Errorf("--chdir %s: directory does not exist", dir)
		case err != nil:
			return fmt.Errorf("--chdir %s: %w", dir, err)
		case !info.IsDir():
			return fmt.Errorf("--chdir %s: not a directory", dir)
		}
		return os.Chdir(dir)
	}
}

// workspaceResult is check --all's result: each discovered project's report,
// checked separately.
type workspaceResult struct {
	SchemaVersion int             `json:"schema_version"`
	Workspace     string          `json:"workspace"`
	Projects      []projectResult `json:"projects"`
}
type projectResult struct {
	Name     string       `json:"name"`
	Root     string       `json:"root"`
	ExitCode int          `json:"exit_code"`
	Result   check.Report `json:"result"`
}

// checkWorkspace checks every project discovered from the working directory
// and exits with the highest project exit code.
func checkWorkspace(cmd *cobra.Command, asJSON bool) error {
	result := workspaceResult{SchemaVersion: schemaVersion}
	root, code, err := project.InspectWorkspace(".", func(p specfile.Project, report check.Report) error {
		if asJSON {
			result.Projects = append(result.Projects, projectResult{Name: p.Name, Root: filepath.ToSlash(p.Root), ExitCode: report.ExitCode(), Result: report})
			return nil
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "# Project: %s\n\n", p.Name); err != nil {
			return err
		}
		if err := writeCheckReport(cmd.OutOrStdout(), report, false); err != nil {
			return err
		}
		_, err := fmt.Fprintln(cmd.OutOrStdout())
		return err
	})
	if err != nil {
		return err
	}
	if asJSON {
		result.Workspace = filepath.ToSlash(root)
		if err := writeJSON(cmd.OutOrStdout(), result); err != nil {
			return err
		}
	}
	if code != 0 {
		return &exitError{code: code}
	}
	return nil
}
