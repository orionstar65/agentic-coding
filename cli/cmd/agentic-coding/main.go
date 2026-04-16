package main

import (
	"embed"

	"bitbucket.org/pryoninc/agentic-coding/cli/cmd"
)

//go:embed templates
var templateFS embed.FS

// version is set at build time via ldflags: -X main.version=<version>
var version = "dev"

func main() {
	cmd.SetTemplateFS(templateFS)
	cmd.Execute(version)
}
