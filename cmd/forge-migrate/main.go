// forge-migrate copies GitHub repositories into Gitea with the official SDK.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/reallife-spark/gitea-forge-tools/internal/forge"
)

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func manifestPath(args []string) string {
	if len(args) > 0 && args[0] != "" {
		return args[0]
	}
	return "config/repos.json"
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "forge-migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	baseURL := envOrDefault("GITEA_URL", "http://10.66.0.3:10009/")
	token := os.Getenv("GITEA_TOKEN")
	ghToken := os.Getenv("GH_TOKEN")
	if token == "" || ghToken == "" {
		return fmt.Errorf("GITEA_TOKEN and GH_TOKEN are required; load them from the credential store")
	}
	path := manifestPath(os.Args[1:])
	manifest, err := forge.LoadManifest(path)
	if err != nil {
		return err
	}
	migrator, err := forge.NewSDKMigrator(baseURL, token, ghToken)
	if err != nil {
		return err
	}
	reportPath := envOrDefault("FORGE_REPORT", "config/migration-report.json")
	report, err := forge.MigrateAll(context.Background(), migrator, manifest, forge.GitHeads, baseURL, reportPath)
	if err != nil {
		return err
	}
	for _, entry := range report.Entries {
		fmt.Printf("%s %s %s\n", entry.Repo, entry.Status, entry.GiteaURL)
	}
	fmt.Println("report:", reportPath)
	return nil
}
