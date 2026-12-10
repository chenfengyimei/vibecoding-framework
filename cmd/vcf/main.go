package main

import (
	"os"

	"github.com/chenfengyimei/vibecoding-framework/internal/cli"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func main() {
	cli.SetResources(resources.FS)
	os.Exit(cli.Run(os.Args[1:]))
}
