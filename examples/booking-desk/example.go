// Package bookingdesk contains the sources installed by dotspec init --example booking-desk.
package bookingdesk

import "embed"

//go:embed dotspec.yaml specs
var Sources embed.FS
