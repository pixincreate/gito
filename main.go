// Command gito manages GitHub pull requests and contribution archives.
package main

import (
	"fmt"
	"os"

	"github.com/pixincreate/gito/cmd"
)

var version = "dev"

func main() {
	if err := cmd.New(version).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
