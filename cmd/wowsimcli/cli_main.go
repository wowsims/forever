package main

import (
	"fmt"
	"os"

	"github.com/wowsims/forever/cmd/wowsimcli/cmd"
	"github.com/wowsims/forever/sim"
	"github.com/wowsims/forever/sim/errorreport"
)

func init() {
	sim.RegisterAll()
}

// Version information.
// This variable is set by the makefile in the release process.
var Version string

func main() {
	defer errorreport.OnExit()
	if err := errorreport.Init("cli", Version); err != nil {
		fmt.Fprintf(os.Stderr, "Error reporting is unavailable: %s\n", err)
	}
	cmd.Execute(Version)
}
