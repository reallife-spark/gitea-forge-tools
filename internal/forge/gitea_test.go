package forge

import (
	"testing"

	gitea "gitea.dev/sdk"
)

func TestSDKMigrateOptionEnablesMirrorAndMetadata(t *testing.T) {
	repo := Repo{
		Owner:       "reallife-spark",
		Name:        "whisper",
		CloneAddr:   "https://github.com/reallife-spark/whisper.git",
		Private:     true,
		Description: "voice",
		TargetOwner: "reallife-spark",
	}
	opt := sdkMigrateOption(repo, "token-value")
	if opt.RepoOwner != "reallife-spark" || opt.RepoName != "whisper" || opt.CloneAddr != repo.CloneAddr {
		t.Fatalf("unexpected target: %+v", opt)
	}
	if opt.Service != gitea.GitServiceGithub || opt.AuthToken != "token-value" || opt.Mirror {
		t.Fatalf("unexpected service/auth/mirror: %+v", opt)
	}
	if !opt.Private || opt.Description != "voice" {
		t.Fatalf("unexpected visibility/description: %+v", opt)
	}
	if !opt.Wiki || !opt.Milestones || !opt.Labels || !opt.Issues || !opt.PullRequests || !opt.Releases || !opt.LFS {
		t.Fatalf("metadata was not enabled: %+v", opt)
	}
}

func TestCurrentUserNamespaceIsNotCreatedAsOrg(t *testing.T) {
	if needsOrg("reallife-spark", "reallife-spark") {
		t.Fatal("authenticated user must not be created as an org")
	}
	if needsOrg("reallife-spark", "Reallife-Spark") {
		t.Fatal("owner comparison must be case-insensitive")
	}
	if !needsOrg("reallife-spark", "mattpocock") {
		t.Fatal("a different owner still needs an org")
	}
}

func TestArchiveOnlySkipsForgeMetadata(t *testing.T) {
	repo := Repo{Owner: "mattpocock", Name: "skills", CloneAddr: "https://github.com/mattpocock/skills.git", ArchiveOnly: true}
	opt := sdkMigrateOption(repo, "token-value")
	if !opt.LFS {
		t.Fatal("archive migration should still import LFS objects")
	}
	if opt.Wiki || opt.Milestones || opt.Labels || opt.Issues || opt.PullRequests || opt.Releases {
		t.Fatalf("archive migration imported metadata: %+v", opt)
	}
}

func TestTransientStatusClassification(t *testing.T) {
	for code, want := range map[int]bool{408: true, 429: true, 500: true, 502: true, 503: true, 504: true, 400: false, 401: false, 404: false, 422: false} {
		if got := isTransientStatus(code); got != want {
			t.Errorf("isTransientStatus(%d) = %v, want %v", code, got, want)
		}
	}
}
