// Command generate-man writes the release manual to standard output.
package main

import (
	"io"
	"log"
	"os"
	"time"

	"github.com/dotspec-md/dotspec/internal/cli"
	"github.com/spf13/cobra/doc"
)

func main() {
	root := cli.NewRoot(io.Discard)
	root.DisableAutoGenTag = true
	epoch := time.Unix(0, 0).UTC()
	header := &doc.GenManHeader{Date: &epoch, Title: "DOTSPEC", Section: "1", Source: "dotspec", Manual: "dotspec manual"}
	if err := doc.GenMan(root, header, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
