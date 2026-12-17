// gitea-issue files and updates issues on the daily Gitea forge.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/reallife-spark/gitea-forge-tools/internal/forge"
)

func main() {
	if err := forge.RunIssuePR(context.Background(), "issue", os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gitea-issue:", err)
		os.Exit(1)
	}
}
