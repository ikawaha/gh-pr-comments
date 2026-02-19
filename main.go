package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/ikawaha/gh-pr-comments/cmd"
)

func main() {
	if err := cmd.Run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
