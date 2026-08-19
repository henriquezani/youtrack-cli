package main

import (
	"os"

	"github.com/henriquezani/youtrack-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
