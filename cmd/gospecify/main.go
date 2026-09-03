package main

import (
	"fmt"
	"os"

	"github.com/gospecify/gospecify/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%s %s\n", cli.ErrorPrefix(), err.Error())
		os.Exit(cli.ExitCode(err))
	}
}
