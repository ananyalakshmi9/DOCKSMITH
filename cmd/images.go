package cmd

import (
	"docksmith/internal/store"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func Images(args []string) {
	images, err := store.ListImages()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tTAG\tID\tCREATED")
	for _, img := range images {
		id := img.Digest
		if strings.HasPrefix(id, "sha256:") {
			id = id[7:]
		}
		if len(id) > 12 {
			id = id[:12]
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", img.Name, img.Tag, id, img.Created)
	}
	w.Flush()
}
