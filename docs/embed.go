// Package docs embeds the public authoring handbook shipped with dotspec.
package docs

import "embed"

// Root is the repository path used for handbook citations.
const Root = "docs/cli-handbook"

// CheckoutLabel marks optional citations that an installed CLI cannot open.
const CheckoutLabel = "dotspec checkout"

// CheckoutSuffix is appended to the visible link text in the shared Markdown.
const CheckoutSuffix = " (" + CheckoutLabel + ")"

// Publish the landing page, catalog and form directories. The handbook root
// can also contain instructions for repository contributors.
//
//go:embed cli-handbook/README.md cli-handbook/topics.json cli-handbook/*/*
var Files embed.FS

// DiagnosticFiles contains technical references for the handbook and diagnostics.
//
//go:embed reference/diagnostics.json reference/inspection.md reference/layout.md
//go:embed reference/generated-specification.md reference/workspaces.md reference/specification-model.md
//go:embed reference/relationships.md reference/verification-results.md
var DiagnosticFiles embed.FS
