package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BA2F/OneClickConfiguration/internal/app"
)

var version = "dev"

func main() {
	if err := app.Run(context.Background(), os.Args[1:], version, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "oneclick: %v\n", err)
		os.Exit(1)
	}
}
