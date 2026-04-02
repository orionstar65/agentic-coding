package main

import "github.com/pryon/agentic-coding/cli/cmd"

// version is set at build time via ldflags: -X main.version=<version>
var version = "dev"

func main() {
	cmd.Execute(version)
}
