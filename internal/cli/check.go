package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/dotspec-md/dotspec/internal/guide"
	"github.com/dotspec-md/dotspec/internal/project"
	"github.com/dotspec-md/dotspec/internal/specfile"
)

func newCheckCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "check [<path>]", Short: "Check a project, directory or specification file",
		Long:    "Check authored specifications and the reference documents they cite, using the same discovery rules as list. With no <path>, check covers the enclosing project; a directory narrows it to that subtree, and a specification file checks that file and the context it requests. A project declaring systems must have one local root. A whole-project check also checks that the generated specification is current, unless build.enabled is false. With --all, check covers every project discovered in the workspace separately and exits with the highest project exit code.\n\nA passing check means no checked file has an error finding from dotspec's automated checks. " + findingsExit + "\n\nLearn more: dotspec docs docs/reference/inspection.md#check-specifications",
		Example: "dotspec check\ndotspec check internal --json", Args: operands(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			asJSON := jsonOutput(cmd)
			if all, _ := cmd.Flags().GetBool("all"); all {
				if len(args) > 0 {
					return usageError(cmd, "--all checks every project; omit <path>")
				}
				return checkWorkspace(cmd, asJSON)
			}
			report, err := project.Inspect(optionalPath(args))
			if err != nil {
				return err
			}
			return emitCheckReport(cmd.OutOrStdout(), report, asJSON)
		},
	}
	cmd.Flags().Bool("all", false, "check every discovered project separately")
	addJSON(cmd)
	return cmd
}

func emitCheckReport(out io.Writer, report check.Report, asJSON bool) error {
	if err := writeCheckReport(out, report, asJSON); err != nil {
		return err
	}
	return reportStatus(report.ExitCode())
}

func writeCheckReport(out io.Writer, report check.Report, asJSON bool) error {
	if asJSON {
		return writeJSON(out, report)
	}
	var text strings.Builder
	writeDiagnostics(&text, report.Diagnostics)
	if report.Complete && report.Summary.FilesDiscovered == 0 && report.Summary.Errors == 0 {
		text.WriteString("No supported source files found.\n")
	}
	context := report.ExistingContextFiles()
	fmt.Fprintf(&text, "Checked %s in %s (%s): %s, %s; %s.\n",
		count(report.Summary.FilesChecked, "file", "files"), scopeName(report.Scope), scanStatus(report.Complete),
		count(report.Summary.Errors, "error", "errors"), count(report.Summary.Advice, "advisory", "advisories"),
		count(len(context), "context file", "context files"))
	if state := generatedSpecState(report); state != "" {
		fmt.Fprintf(&text, "Generated specification: %s\n", state)
	}
	if len(context) > 0 {
		text.WriteString("\nContext files:\n")
		for _, path := range context {
			fmt.Fprintf(&text, "  %s\n", specfile.CallerPath(path))
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func scanStatus(complete bool) string {
	if complete {
		return "scan complete"
	}
	return "scan incomplete"
}

func writeDiagnostics(text *strings.Builder, findings []diagnostic.Diagnostic) {
	for _, d := range findings {
		fmt.Fprintf(text, "%s\n  %s [%s]", diagnosticPath(d.Location), d.Severity, d.Rule)
		if d.Location.Element != "" {
			fmt.Fprintf(text, " %s", d.Location.Element)
		}
		fmt.Fprintf(text, "\n%s\n", indent(d.Message))
		if guide.HasRule(d.Rule) {
			fmt.Fprintf(text, "  Guide: dotspec docs %s\n", d.Rule)
		}
		for _, related := range d.Related {
			fmt.Fprintf(text, "  Related: %s", diagnosticPath(related))
			if related.Element != "" {
				fmt.Fprintf(text, " (%s)", related.Element)
			}
			text.WriteByte('\n')
		}
		text.WriteByte('\n')
	}
}

// scopeName names a report's scope for text output: the project when the
// scope is the whole project, otherwise the directory.
func scopeName(scope check.Scope) string {
	if scope.Project != nil && scope.Path == scope.Project.Root && scope.Discovery != "direct" {
		return "project " + scope.Project.Name
	}
	return specfile.CallerPath(scope.Path)
}

// generatedSpecState states in words whether a check covered the generated
// specification, or "" when the project does not build one.
func generatedSpecState(report check.Report) string {
	switch report.GeneratedSpec {
	case "checked":
		return "checked"
	case "out-of-scope":
		if report.Scope.Discovery == "direct" {
			return "not checked (focused check)"
		}
		return "not checked (subtree check)"
	case "blocked-by-source":
		return "not checked (source errors prevent building it)"
	case "incomplete":
		return "check incomplete (operational error)"
	}
	return ""
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func diagnosticPath(location diagnostic.Location) string {
	location.Path = specfile.CallerPath(location.Path)
	return location.String()
}
