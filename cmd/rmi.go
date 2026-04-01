package cmd

import (
	"docksmith/internal/store"
	"fmt"
	"os"
)

func Rmi(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: docksmith rmi <name:tag>")
		os.Exit(1)
	}

	imgName := args[0]
	img, err := store.LoadManifest(imgName)
	if err != nil {
		fmt.Printf("Error: image not found\n")
		os.Exit(1)
	}

	for _, layer := range img.Layers {
		store.DeleteLayer(layer.Digest)
	}

	if err := store.DeleteManifest(imgName); err != nil {
		fmt.Printf("Error deleting manifest: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Deleted %s\n", imgName)
}
