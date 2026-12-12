// Package cli implements dotspec's command-line interface.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
)

// Release builds set these through GoReleaser's ldflags.
var version = "dev"
var commit = ""

// Root help states the exit-code policy once. A leaf that can exit 1 says so.
const (
	exitPolicy   = "Exit codes: 0 success (advice is nonfatal), 1 specification findings, 2 invalid invocation or operational failure."
	findingsExit = "Exits 1 when error findings are reported."
)

// A report already written to stdout carries its own findings.
type reportedStatus int

func (s reportedStatus) Error() string { return fmt.Sprintf("report exit status %d", s) }

func reportStatus(code int) error {
	if code == 0 {
		return nil
	}
	return reportedStatus(code)
}

// Run owns process output and status; handlers never exit the process.
func Run(args []string, stdout, stderr io.Writer) int {
	out, errOut := &checkedWriter{Writer: stdout}, &checkedWriter{Writer: stderr}
	root := NewRoot(out)
	root.SetArgs(args)
	root.SetErr(errOut)
	// Cobra handles --help before validating arguments, even for a typo
	// like "new requirment --help". Validate the already parsed group here.
	help := root.HelpFunc()
	var helpErr error
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd.HasSubCommands() {
			if helpErr = subcommands(cmd, cmd.Flags().Args()); helpErr != nil {
				return
			}
		}
		help(cmd, args)
	})
	// -C changes the process working directory for this invocation only.
	if cwd, err := os.Getwd(); err == nil {
		defer func() { _ = os.Chdir(cwd) }()
	}
	err := root.Execute()
	if helpErr != nil {
		err = helpErr
	}
	if out.err != nil {
		err = out.err
	}
	code := 0
	if err != nil {
		var reported reportedStatus
		var finding *diagnostic.Diagnostic
		switch {
		case errors.As(err, &reported):
			code = int(reported)
		case errors.As(err, &finding):
			code = 1
		default:
			code = 2
		}
		if reported == 0 {
			_, _ = fmt.Fprintf(errOut, "dotspec: %s\n", errorMessage(err))
		}
	}
	if errOut.err != nil {
		return 2
	}
	return code
}

// checkedWriter catches output failures even in upstream help/completion paths
// whose callback interfaces cannot return an error.
type checkedWriter struct {
	io.Writer
	err error
}

func (w *checkedWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	if err != nil && w.err == nil {
		w.err = err
	}
	return n, err
}

// build is the identity Go records in the binary. A release commit set
// through ldflags takes the place of the recorded VCS settings.
type build struct {
	module   string // main module version, such as v1.2.3, when Go recorded one
	revision string // source commit
	dirty    bool   // the recorded commit had local modifications
}

func readBuild() build {
	b := build{revision: commit}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return b
	}
	if info.Main.Version != "(devel)" {
		b.module = info.Main.Version
	}
	if commit != "" {
		return b
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			b.revision = setting.Value
		case "vcs.modified":
			b.dirty = setting.Value == "true"
		}
	}
	return b
}

func buildVersion() string {
	b := readBuild()
	v, revision := version, b.revision
	if v == "dev" && b.module != "" {
		v = b.module
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}
	if revision != "" {
		v += " (" + revision + ")"
	}
	return v
}

// citationRevision names the dotspec source that applied bundled quality
// models cite. A modified working tree has none, so apply cites the embedded
// bytes by digest.
func citationRevision() string {
	b := readBuild()
	switch {
	case b.dirty:
		return ""
	case b.revision != "":
		return b.revision
	case strings.HasPrefix(b.module, "v"):
		return b.module
	}
	return ""
}

// NewRoot is side-effect free: documentation and execution share this tree.
func NewRoot(out io.Writer) *cobra.Command {
	root := &cobra.Command{Use: "dotspec", Short: "Specify what software must do and why, alongside its code",
		Long: "Write Markdown specifications alongside your code, check their sources and build a linked specification for review.\n\n" +
			"Kinds: run dotspec new --help. Handbook: run dotspec docs.\n\n" + exitPolicy,
		Example: "dotspec init \"Booking desk\"\ndotspec new requirement avoid-double-booking\ndotspec build\ndotspec check",
		Version: buildVersion(), SilenceUsage: true, SilenceErrors: true,
		Args: subcommands, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.SetVersionTemplate("dotspec {{.Version}}\n")
	addChdir(root)
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w; see %s --help", err, cmd.CommandPath())
	})
	for _, g := range []struct {
		id       string
		commands []*cobra.Command
	}{
		{"Author:", []*cobra.Command{newInitCommand(), newNewCommand()}},
		{"Inspect:", []*cobra.Command{newCheckCommand(), newListCommand(), newSourcesCommand()}},
		{"Publish:", []*cobra.Command{newBuildCommand(), newSnapshotCommand()}},
		{"Install:", []*cobra.Command{newUpgradeCommand()}},
		{"Help:", []*cobra.Command{newDocsCommand()}},
	} {
		root.AddGroup(&cobra.Group{ID: g.id, Title: g.id})
		for _, cmd := range g.commands {
			cmd.GroupID = g.id
			root.AddCommand(cmd)
		}
	}
	// Cobra captures the completion writer when constructing these commands.
	root.SetOut(out)
	root.InitDefaultHelpFlag()
	root.InitDefaultVersionFlag()
	root.SetHelpCommandGroupID("Help:")
	root.InitDefaultHelpCmd()
	root.SetCompletionCommandGroupID("Help:")
	root.InitDefaultCompletionCmd()
	for _, cmd := range root.Commands() {
		switch cmd.Name() {
		case "help":
			cmd.Args = helpTopic
		case "completion":
			// A non-runnable group would silently show help for an unknown shell.
			cmd.Args = subcommands
			cmd.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
		}
	}
	indentExamples(root)
	return root
}

// indentExamples sets examples off from their heading in plain help, as
// Cobra's own commands do. The generated reference trims the indent.
func indentExamples(cmd *cobra.Command) {
	if cmd.Example != "" {
		cmd.Example = indent(cmd.Example)
	}
	for _, child := range cmd.Commands() {
		indentExamples(child)
	}
}

func indent(value string) string {
	return "  " + strings.ReplaceAll(value, "\n", "\n  ")
}
