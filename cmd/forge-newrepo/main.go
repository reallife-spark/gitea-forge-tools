// forge-newrepo creates the Gitea repo as origin. GitHub is opt-in via --github.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/reallife-spark/gitea-forge-tools/internal/forge"
)

func parseArgs(args []string) (forge.RepoSpec, error) {
	// Private by default (ADR 0009: GitHub is a private archive; invitation-only).
	spec := forge.RepoSpec{Private: true}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--owner", "--name", "--path", "--spine":
			if i+1 >= len(args) {
				return spec, fmt.Errorf("%s needs a value", args[i])
			}
			i++
			switch args[i-1] {
			case "--owner":
				spec.Owner = args[i]
			case "--name":
				spec.Name = args[i]
			case "--path":
				spec.Path = args[i]
			case "--spine":
				spec.Spine = args[i]
			}
		case "--private":
			spec.Private = true
		case "--public":
			spec.Private = false
		case "--github":
			spec.WithGitHub = true
		default:
			return spec, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	if spec.Owner == "" || spec.Name == "" {
		return spec, fmt.Errorf("--owner and --name are required")
	}
	if spec.Path == "" {
		return spec, fmt.Errorf("--path is required")
	}
	// GitHub mirrors are never public (ADR 0009: private archive, invitation-only).
	if spec.WithGitHub && !spec.Private {
		return spec, fmt.Errorf("--github mirrors must be private (invitation-only); remove --public")
	}
	return spec, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "forge-newrepo:", err)
		os.Exit(1)
	}
}

func run() error {
	spec, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}
	token := os.Getenv("GITEA_TOKEN")
	if token == "" {
		return fmt.Errorf("GITEA_TOKEN is required; load it from the credential store")
	}
	creds := "http://10.66.0.3:10009/"
	if url := os.Getenv("GITEA_URL"); url != "" {
		creds = url
	}
	gitea, err := forge.NewSDKCreator(creds, token)
	if err != nil {
		return err
	}
	result, err := forge.CreateNewRepo(context.Background(), spec, gitea, &forge.GHCreator{})
	if err != nil {
		return err
	}
	fmt.Printf("Gitea (origin): %s\nGitea canonical: %t\n", result.GiteaURL, result.GiteaCanonical)
	if result.GitHubURL != "" {
		fmt.Printf("GitHub (opt-in mirror, private): %s\n", result.GitHubURL)
	}
	if result.OwnerMapping != "" {
		fmt.Println("owner mapping:", result.OwnerMapping)
	}
	return nil
}
