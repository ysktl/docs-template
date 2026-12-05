package docstemplate

import "embed"

// EmbeddedTemplates bundles the documentation scale templates and shared guides
// so the setup CLI/TUI works as a standalone binary from any directory.
//
//go:embed small middle large CLAUDE.md AGENTS.md SCALE_GUIDE.md ADR.md ADR_RULES.md
var EmbeddedTemplates embed.FS
