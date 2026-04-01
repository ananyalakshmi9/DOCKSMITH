package cmd

import (
	"docksmith/internal/runtime"
	"docksmith/internal/store"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(args []string) {
	var envOverrides []string
	var runArgs []string
	var image string

	for i := 0; i < len(args); i++ {
		if args[i] == "-e" && i+1 < len(args) {
			envOverrides = append(envOverrides, args[i+1])
			i++
		} else if strings.HasPrefix(args[i], "-e=") {
			envOverrides = append(envOverrides, strings.TrimPrefix(args[i], "-e="))
		} else if image == "" {
			image = args[i]
		} else {
			runArgs = append(runArgs, args[i])
		}
	}

	if image == "" {
		fmt.Println("Usage: docksmith run <name:tag> [cmd...] [-e KEY=VALUE] ...")
		os.Exit(1)
	}

	img, err := store.LoadManifest(image)
	if err != nil {
		fmt.Printf("Error: image not found %s\n", image)
		os.Exit(1)
	}

	cmdToRun := img.Config.Cmd
	if len(runArgs) > 0 {
		cmdToRun = runArgs
	}

	if len(cmdToRun) == 0 {
		fmt.Println("Error: No CMD in image and no cmd given at runtime")
		os.Exit(1)
	}

	rootfs, err := os.MkdirTemp("", "docksmith-run-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(rootfs)

	for _, layer := range img.Layers {
		store.ExtractLayer(layer.Digest, rootfs)
	}

	envMap := make(map[string]string)
	for _, e := range img.Config.Env {
		pts := strings.SplitN(e, "=", 2)
		if len(pts) == 2 {
			envMap[pts[0]] = pts[1]
		}
	}
	for _, e := range envOverrides {
		pts := strings.SplitN(e, "=", 2)
		if len(pts) == 2 {
			envMap[pts[0]] = pts[1]
		}
	}

	var finalEnv []string
	for k, v := range envMap {
		finalEnv = append(finalEnv, fmt.Sprintf("%s=%s", k, v))
	}

	workDir := img.Config.WorkingDir
	if workDir == "" {
		workDir = "/"
	}

	err = runtime.RunIsolated(rootfs, cmdToRun, finalEnv, workDir)
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
