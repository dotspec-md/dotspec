package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dotspec-md/dotspec/internal/diagnostic"
	"github.com/spf13/cobra"
)

// usageError states what is wrong with an invocation and where to find its usage.
func usageError(cmd *cobra.Command, problem string) error {
	if cmd.HasParent() {
		problem = strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ") + ": " + problem
	}
	return fmt.Errorf("%s; see %s --help", problem, cmd.CommandPath())
}

// subcommands validates a command group. Cobra suggests corrections only for
// groups without an Args validator, and such a group would accept a misspelled
// subcommand as an operand and print its help with status 0.
func subcommands(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	problem := fmt.Sprintf("unknown command %q for %q", args[0], cmd.CommandPath())
	if cmd.SuggestionsMinimumDistance <= 0 {
		cmd.SuggestionsMinimumDistance = 2
	}
	if suggestions := cmd.SuggestionsFor(args[0]); len(suggestions) > 0 {
		return fmt.Errorf("%s; did you mean %s?", problem, quoteAll(suggestions))
	}
	return fmt.Errorf("%s; see %s --help", problem, cmd.CommandPath())
}

func quoteAll(values []string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	return strings.Join(quoted, " or ")
}

// operands accepts between minimum and maximum positional arguments (a
// negative maximum is unbounded) and names a missing one by its placeholder in
// the command's usage line.
func operands(minimum, maximum int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		switch {
		case len(args) < minimum:
			// Each command requires at most one leading operand.
			_, placeholder, _ := strings.Cut(cmd.Use, " ")
			missing, _, _ := strings.Cut(placeholder, "|")
			missing = strings.TrimSuffix(missing, "...")
			return usageError(cmd, "missing "+missing)
		case maximum >= 0 && len(args) > maximum:
			return usageError(cmd, fmt.Sprintf("unexpected argument %q", args[maximum]))
		}
		return nil
	}
}

// errorMessage renders a failure for standard error. A filesystem failure
// names its path and the problem in plain words, and paths near the working
// directory print relative to it.
func errorMessage(err error) string {
	message := err.Error()
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		message = strings.Replace(message, pathError.Error(), pathError.Path+": "+diagnostic.FileProblem(pathError), 1)
	}
	return relativePaths(message)
}

// relativePaths rewrites absolute paths within or up to two levels above the
// working directory. Other absolute paths, such as one the caller typed, stay
// as written.
func relativePaths(message string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return message
	}
	bases := []string{cwd}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil && resolved != cwd {
		bases = append(bases, resolved)
	}
	type prefix struct{ dir, relative string }
	var prefixes []prefix
	for _, base := range bases {
		dir, relative := base, "."
		for range 3 {
			if filepath.Dir(dir) == dir {
				break
			}
			prefixes = append(prefixes, prefix{dir, relative})
			dir, relative = filepath.Dir(dir), filepath.Join(relative, "..")
		}
	}
	// Replace longer prefixes first so a parent never claims a nested path.
	sort.SliceStable(prefixes, func(i, j int) bool { return len(prefixes[i].dir) > len(prefixes[j].dir) })
	for _, p := range prefixes {
		message = replacePath(message, p.dir, p.relative)
	}
	return message
}

// replacePath replaces dir where it appears as a whole path or as the start of
// one, never in the middle of a longer name.
func replacePath(message, dir, relative string) string {
	var out strings.Builder
	for {
		i := strings.Index(message, dir)
		if i < 0 {
			out.WriteString(message)
			return out.String()
		}
		before, after := message[:i], message[i+len(dir):]
		out.WriteString(before)
		switch {
		case before != "" && pathByte(before[len(before)-1]):
			out.WriteString(dir)
		case strings.HasPrefix(after, string(filepath.Separator)):
			if relative == "." {
				after = after[1:]
			} else {
				out.WriteString(relative)
			}
		case pathEnd(after):
			out.WriteString(relative)
			if strings.HasPrefix(after, ".") {
				// A closing full stop must not read as part of "." or "..".
				out.WriteString(string(filepath.Separator))
			}
		default:
			out.WriteString(dir)
		}
		message = after
	}
}

// pathEnd reports whether a path ends before rest, which may start with a
// closing full stop.
func pathEnd(rest string) bool {
	rest = strings.TrimPrefix(rest, ".")
	return rest == "" || !pathByte(rest[0])
}

func pathByte(c byte) bool {
	return c == '/' || c == '\\' || c == '.' || c == '-' || c == '_' ||
		c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// Cobra would otherwise print the parent command's help for an unknown topic.
func helpTopic(cmd *cobra.Command, args []string) error {
	target, rest, err := cmd.Root().Find(args)
	if err != nil {
		return err
	}
	return subcommands(target, rest)
}
