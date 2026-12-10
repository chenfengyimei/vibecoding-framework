package main

import (
	"os"

	"github.com/chenfeng/vibecoding-framework/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
