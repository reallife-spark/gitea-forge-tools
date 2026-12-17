package forge

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Creator creates a repository in one forge and returns its URL.
type Creator interface {
	Create(ctx context.Context, owner, name string, private bool) (string, error)
}

// RepoSpec describes a new /mnt/knowledge unit.
type RepoSpec struct {
	Owner      string
	Name       string
	Path       string
	Private    bool
	Spine      string
	WithGitHub bool
}

// CreateResult is printed by forge-newrepo after Gitea is created.
type CreateResult struct {
	GiteaURL       string
	GitHubURL      string
	GiteaCanonical bool
	OwnerMapping   string
}

// CreateNewRepo creates the Gitea repo and points origin at it. GitHub is
// created and configured as a mirror only when WithGitHub is set.
func CreateNewRepo(ctx context.Context, spec RepoSpec, gitea, github Creator) (CreateResult, error) {
	var result CreateResult
	if spec.WithGitHub && !spec.Private {
		return result, fmt.Errorf("refusing to create a public GitHub mirror; GitHub mirrors must be private (ADR 0009)")
	}
	var githubURL string
	if spec.WithGitHub {
		var err error
		githubURL, err = github.Create(ctx, spec.Owner, spec.Name, spec.Private)
		if err != nil {
			return result, fmt.Errorf("create GitHub repo: %w", err)
		}
	}
	giteaURL, owner, err := createGiteaWithFallback(ctx, gitea, spec.Owner, spec.Name, spec.Private)
	if err != nil {
		return result, fmt.Errorf("create Gitea repo: %w", err)
	}
	// Gitea's HTML URL carries the public /gitea/ proxy prefix. Direct LAN git
	// HTTP is served at the root, so normalise before writing the remote.
	giteaURL = lanCloneURL(giteaURL)
	if err := setRemote(ctx, spec.Path, "origin", giteaURL); err != nil {
		return result, err
	}
	if spec.WithGitHub {
		if err := setRemote(ctx, spec.Path, "github", githubURL); err != nil {
			return result, err
		}
	}
	result = CreateResult{GiteaURL: giteaURL, GitHubURL: githubURL, GiteaCanonical: true}
	if owner != spec.Owner {
		result.OwnerMapping = spec.Owner + " -> " + owner
	}
	return result, nil
}

// lanCloneURL converts a Gitea HTML URL with the public proxy prefix into the
// LAN clone URL. Non-Gitea URLs and already-normalised URLs are left alone.
func lanCloneURL(url string) string {
	if !strings.Contains(url, "/gitea/") {
		return url
	}
	normalised := strings.Replace(url, "/gitea/", "/", 1)
	if !strings.HasSuffix(normalised, ".git") {
		normalised += ".git"
	}
	return normalised
}

func createGiteaWithFallback(ctx context.Context, gitea Creator, owner, name string, private bool) (url, actualOwner string, err error) {
	url, err = gitea.Create(ctx, targetOwner(owner), name, private)
	if err == nil || targetOwner(owner) == "reallife-spark" {
		return url, targetOwner(owner), err
	}
	url, fallbackErr := gitea.Create(ctx, "reallife-spark", name, private)
	if fallbackErr != nil {
		return "", "", fmt.Errorf("%v; fallback reallife-spark: %w", err, fallbackErr)
	}
	return url, "reallife-spark", nil
}

func targetOwner(owner string) string {
	return strings.ToLower(strings.TrimSpace(owner))
}

func setRemote(ctx context.Context, path, name, url string) error {
	args := []string{"-C", path, "remote", "add", name, url}
	if _, err := exec.CommandContext(ctx, "git", args...).CombinedOutput(); err != nil {
		setArgs := []string{"-C", path, "remote", "set-url", name, url}
		if out2, err2 := exec.CommandContext(ctx, "git", setArgs...).CombinedOutput(); err2 != nil {
			return fmt.Errorf("set remote %s: %v: %s", name, err2, out2)
		}
	}
	return nil
}
