// Command wallforge is a vector wallpaper generator: colours in, SVG or PNG out.
package main

import (
	"fmt"
	"os"

	"github.com/0mega24/wallforge/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "wallforge: error:", err)
		os.Exit(2)
	}
}
