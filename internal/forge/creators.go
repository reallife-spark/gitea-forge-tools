package forge

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	gitea "gitea.dev/sdk"
)

// SDKCreator creates Gitea repositories through the service API.
type SDKCreator struct {
	client *gitea.Client
}

// NewSDKCreator builds a Gitea creator from a base URL and token.
func NewSDKCreator(baseURL, token string) (*SDKCreator, error) {
	client, err := gitea.NewClient(baseURL, gitea.SetToken(token))
	if err != nil {
		return nil, fmt.Errorf("gitea client: %w", err)
	}
	return &SDKCreator{client: client}, nil
}

// Create makes a repository under the requested owner.
func (c *SDKCreator) Create(ctx context.Context, owner, name string, private bool) (string, error) {
	opt := sdkCreateOption(private)
	opt.Name = name
	repo, _, err := c.client.Admin.CreateRepo(ctx, owner, opt)
	if err != nil {
		return "", err
	}
	return repo.HTMLURL, nil
}

func sdkCreateOption(private bool) gitea.CreateRepoOption {
	return gitea.CreateRepoOption{
		Private:  private,
		AutoInit: false,
	}
}

// GHCreator creates GitHub repositories with the gh CLI. It never pushes.
type GHCreator struct{}

// Create runs gh repo create and returns the printed repository URL.
func (c *GHCreator) Create(ctx context.Context, owner, name string, private bool) (string, error) {
	visibility := "--public"
	if private {
		visibility = "--private"
	}
	cmd := exec.CommandContext(ctx, "gh", "repo", "create", owner+"/"+name, visibility, "--confirm")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh repo create: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
