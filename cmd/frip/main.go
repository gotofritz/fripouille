package main

import (
	"os"

	"github.com/gotofritz/fripouille/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
