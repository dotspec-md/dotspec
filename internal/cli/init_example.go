package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	bookingdesk "github.com/dotspec-md/dotspec/examples/booking-desk"
	"github.com/dotspec-md/dotspec/internal/specdoc"
	"github.com/dotspec-md/dotspec/internal/specfile"
	"github.com/spf13/cobra"
)

func initExample(cmd *cobra.Command, name string) (err error) {
	if name != "booking-desk" {
		return usageError(cmd, "unknown example "+name+"; choose booking-desk")
	}
	if err = os.Mkdir(name, 0755); err != nil {
		return fmt.Errorf("create example directory %s: %w", name, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(name))
		}
	}()
	if err = os.CopyFS(name, bookingdesk.Sources); err != nil {
		return err
	}
	project, err := specfile.FindProject(name)
	if err != nil {
		return err
	}
	plan, findings := planSpec(project)
	if plan == nil {
		return fmt.Errorf("cannot build example: %v", findings.Diagnostics)
	}
	if _, err = specdoc.Write(project.Root, plan); err != nil {
		return err
	}
	report := filepath.ToSlash(filepath.Join(name, "specification/requirements/prevent-a-second-reservation.requirement.spec-report.md"))
	source := filepath.ToSlash(filepath.Join(name, "specs/requirements/avoid-double-booking.requirement.spec.md"))
	if jsonOutput(cmd) {
		return writeJSON(cmd.OutOrStdout(), map[string]any{"schema_version": schemaVersion, "project": name, "report": report, "source": source})
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Open %s\nEdit %s to change what the desk promises when a room is already booked.\nRun dotspec -C %s build, then reopen the report.\n", report, source, name)
	return err
}
