package browserautotool

import "embed"

// Embedded sidecar sources. node_modules is not embedded; EnsureSidecar runs npm ci.
//
//go:embed sidecar/server.mjs sidecar/package.json sidecar/package-lock.json
var sidecarEmbed embed.FS
