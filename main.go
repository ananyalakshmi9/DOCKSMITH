package main

import (
	"docksmith/cmd"
	"docksmith/internal/runtime"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "internal-init" {
		if err := runtime.RunInit(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subCmd := os.Args[1]
	args := os.Args[2:]

	switch subCmd {
	case "build":
		cmd.Build(args)
	case "run":
		cmd.Run(args)
	case "images":
		cmd.Images(args)
	case "rmi":
		cmd.Rmi(args)
	default:
		fmt.Printf("Unknown command %s\n", subCmd)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Commands: build, run, images, rmi")
}
