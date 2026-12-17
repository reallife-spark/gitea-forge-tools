package forge

import (
	"context"
	"fmt"
	"strings"

	gitea "gitea.dev/sdk"
)

// SDKMigrator implements Migrator with the official Gitea Go SDK service API.
type SDKMigrator struct {
	client      *gitea.Client
	ghToken     string
	currentUser string
}

// NewSDKMigrator creates an SDK client. Tokens stay in memory and are never logged.
func NewSDKMigrator(baseURL, giteaToken, ghToken string) (*SDKMigrator, error) {
	client, err := gitea.NewClient(baseURL, gitea.SetToken(giteaToken))
	if err != nil {
		return nil, fmt.Errorf("gitea client: %w", err)
	}
	user, _, err := client.Users.GetMyUserInfo(context.Background())
	if err != nil {
		return nil, fmt.Errorf("gitea current user: %w", err)
	}
	return &SDKMigrator{client: client, ghToken: ghToken, currentUser: user.UserName}, nil
}

// needsOrg reports whether an owner is a namespace that must be created as an org.
// The authenticated user already exists as a user and cannot be created as an org.
func needsOrg(currentUser, owner string) bool {
	return !strings.EqualFold(currentUser, owner)
}

// EnsureOwner creates the target owner namespace when it is missing.
func (m *SDKMigrator) EnsureOwner(ctx context.Context, owner string) error {
	if !needsOrg(m.currentUser, owner) {
		return nil
	}
	if _, _, err := m.client.Organizations.GetOrg(ctx, owner); err == nil {
		return nil
	}
	if _, _, err := m.client.Organizations.CreateOrg(ctx, gitea.CreateOrgOption{Name: owner, Description: "Migration namespace for GitHub repositories"}); err != nil {
		return fmt.Errorf("create owner %s: %w", owner, err)
	}
	return nil
}

// Migrate copies one GitHub repository into Gitea as a mirror.
func (m *SDKMigrator) Migrate(ctx context.Context, repo Repo) error {
	_, resp, err := m.client.Repositories.MigrateRepo(ctx, sdkMigrateOption(repo, m.ghToken))
	if err != nil {
		if resp != nil && isTransientStatus(resp.StatusCode) {
			return NewTransientError(err)
		}
		return err
	}
	return nil
}

func sdkMigrateOption(repo Repo, token string) gitea.MigrateRepoOption {
	owner := repo.TargetOwner
	if owner == "" {
		owner = repo.Owner
	}
	// External owners are archive copies: importing their issue/PR history is
	// slow and not part of the daily forge. Canonical repos keep full metadata.
	metadata := !repo.ArchiveOnly
	return gitea.MigrateRepoOption{
		RepoName:  repo.Name,
		RepoOwner: owner,
		CloneAddr: repo.CloneAddr,
		Service:   gitea.GitServiceGithub,
		AuthToken: token,
		// Gitea 28 skips metadata import for mirror migrations. Canonicality
		// comes from the local origin remote, not this flag.
		Mirror:       false,
		Private:      repo.Private,
		Description:  repo.Description,
		Wiki:         metadata,
		Milestones:   metadata,
		Labels:       metadata,
		Issues:       metadata,
		PullRequests: metadata,
		Releases:     metadata,
		LFS:          true,
	}
}

func isTransientStatus(code int) bool {
	switch code {
	case 408, 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}
