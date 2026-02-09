package main

import (
	"fmt"
	"os"

	"github.com/Mercury0226/vibevault/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
