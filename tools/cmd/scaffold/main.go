package main

import (
	"os"

	"github.com/wasinuddy/ai-b2b-saas-template/tools/scaffold"
)

func main() {
	os.Exit(scaffold.Main(os.Args[1:]))
}
