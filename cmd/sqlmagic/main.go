package main

import (
	"os"

	"sqlmagic/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Deps{}))
}
