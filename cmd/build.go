package cmd

import (
	"docksmith/internal/builder"
	"flag"
	"fmt"
	"os"
)

func Build(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	tag := fs.String("t", "", "Image name and tag (name:tag)")
	noCache := fs.Bool("no-cache", false, "Do not use cache")

	fs.Parse(args)
	if fs.NArg() < 1 || *tag == "" {
		fmt.Println("Usage: docksmith build -t <name:tag> [--no-cache] <context-dir>")
		os.Exit(1)
	}

	err := builder.Execute(*tag, fs.Arg(0), *noCache)
	if err != nil {
		fmt.Printf("Build error: %v\n", err)
		os.Exit(1)
	}
}
