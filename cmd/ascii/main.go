package main

import (
	"os"

	"github.com/hangarbay/ascii.lang/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
