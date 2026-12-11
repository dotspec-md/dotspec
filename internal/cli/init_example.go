package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	bookingdesk "github.com/dotspec-md/dotspec/examples/booking-desk"
	"github.com/dotspec-md/dotspec/internal/project"
)

func initExample(cmd *cobra.Command, name string) error {
	if name != "booking-desk" {
		return usageError(cmd, "unknown example "+name+"; choose booking-desk")
	}
	if err := project.InstallExample(name, bookingdesk.Sources); err != nil {
		return err
	}
	report := filepath.ToSlash(filepath.Join(name, "specification/requirements/prevent-a-second-reservation.requirement.spec-report.md"))
	source := filepath.ToSlash(filepath.Join(name, "specs/requirements/avoid-double-booking.requirement.spec.md"))
	if jsonOutput(cmd) {
		return writeJSON(cmd.OutOrStdout(), map[string]any{"schema_version": schemaVersion, "project": name, "report": report, "source": source})
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Open %s\nEdit %s to change what the desk promises when a room is already booked.\nRun dotspec -C %s build, then reopen the report.\n", report, source, name)
	return err
}
