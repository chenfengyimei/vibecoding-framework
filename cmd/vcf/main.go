package main

import (
	"os"

	"github.com/chenfengyimei/vibecoding-framework/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
