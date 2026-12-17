// gitea-pr files and updates pull requests on the daily Gitea forge.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/reallife-spark/gitea-forge-tools/internal/forge"
)

func main() {
	if err := forge.RunIssuePR(context.Background(), "pr", os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gitea-pr:", err)
		os.Exit(1)
	}
}
