package forge

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

type fakeCreator struct {
	url  string
	err  error
	seen []string
}

func (f *fakeCreator) Create(_ context.Context, owner, name string, _ bool) (string, error) {
	f.seen = append(f.seen, owner+"/"+name)
	if f.err != nil {
		return "", f.err
	}
	return f.url, nil
}

func TestCreateNewRepoConfiguresDualRemotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-repo")
	if out, err := exec.Command("git", "init", "-q", path).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	gitea := &fakeCreator{url: "http://10.66.0.3:10009/reallife-spark/demo"}
	github := &fakeCreator{url: "https://github.com/reallife-spark/demo.git"}

	result, err := CreateNewRepo(context.Background(), RepoSpec{Owner: "reallife-spark", Name: "demo", Path: path, Private: true, Spine: "minimal", WithGitHub: true}, gitea, github)
	if err != nil {
		t.Fatalf("CreateNewRepo: %v", err)
	}
	if result.GiteaURL != gitea.url || result.GitHubURL != github.url || !result.GiteaCanonical {
		t.Fatalf("unexpected result: %+v", result)
	}
	for remote, want := range map[string]string{"origin": gitea.url, "github": github.url} {
		out, err := exec.Command("git", "-C", path, "remote", "get-url", remote).Output()
		if err != nil {
			t.Fatalf("remote %s: %v", remote, err)
		}
		if got := string(out[:len(out)-1]); got != want {
			t.Errorf("remote %s = %q, want %q", remote, got, want)
		}
	}
	if len(gitea.seen) != 1 || len(github.seen) != 1 {
		t.Fatalf("creators not called exactly once: %+v %+v", gitea.seen, github.seen)
	}
}

func TestCreateNewRepoGiteaOnlyByDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-repo")
	if out, err := exec.Command("git", "init", "-q", path).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	gitea := &fakeCreator{url: "http://10.66.0.3:10009/reallife-spark/demo"}
	github := &fakeCreator{url: "https://github.com/reallife-spark/demo.git"}

	result, err := CreateNewRepo(context.Background(), RepoSpec{Owner: "reallife-spark", Name: "demo", Path: path, Private: true}, gitea, github)
	if err != nil {
		t.Fatalf("CreateNewRepo: %v", err)
	}
	if result.GiteaURL != gitea.url || result.GitHubURL != "" || !result.GiteaCanonical {
		t.Fatalf("unexpected result: %+v", result)
	}
	if out, err := exec.Command("git", "-C", path, "remote", "get-url", "origin").Output(); err != nil || string(out[:len(out)-1]) != gitea.url {
		t.Fatalf("origin = %q, %v", out, err)
	}
	if out, err := exec.Command("git", "-C", path, "remote", "get-url", "github").Output(); err == nil {
		t.Fatalf("github remote should be absent, got %q", out)
	}
	if len(gitea.seen) != 1 || len(github.seen) != 0 {
		t.Fatalf("creators called unexpectedly: gitea=%+v github=%+v", gitea.seen, github.seen)
	}
}

func TestCreateNewRepoRefusesPublicGitHubMirror(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-repo")
	if out, err := exec.Command("git", "init", "-q", path).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	gitea := &fakeCreator{url: "http://10.66.0.3:10009/reallife-spark/demo"}
	github := &fakeCreator{url: "https://github.com/reallife-spark/demo.git"}

	if _, err := CreateNewRepo(context.Background(), RepoSpec{Owner: "reallife-spark", Name: "demo", Path: path, Private: false, WithGitHub: true}, gitea, github); err == nil {
		t.Fatal("expected error for public GitHub mirror")
	}
	if len(gitea.seen) != 0 || len(github.seen) != 0 {
		t.Fatalf("creators must not be called: gitea=%+v github=%+v", gitea.seen, github.seen)
	}
}

func TestCreateNewRepoStopsWhenGitHubCreationFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-repo")
	if out, err := exec.Command("git", "init", "-q", path).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	gitea := &fakeCreator{url: "http://10.66.0.3:10009/reallife-spark/demo"}
	github := &fakeCreator{err: errors.New("github create denied")}

	if _, err := CreateNewRepo(context.Background(), RepoSpec{Owner: "reallife-spark", Name: "demo", Path: path, WithGitHub: true}, gitea, github); err == nil {
		t.Fatal("expected creator failure")
	}
	if out, err := exec.Command("git", "-C", path, "remote").Output(); err != nil || len(out) != 0 {
		t.Fatalf("remotes changed after failed creation: %q, %v", out, err)
	}
}

func TestLanCloneURLDropsPublicSubpath(t *testing.T) {
	in := "http://10.66.0.3:10009/gitea/reallife-spark/demo"
	want := "http://10.66.0.3:10009/reallife-spark/demo.git"
	if got := lanCloneURL(in); got != want {
		t.Fatalf("lanCloneURL(%q) = %q, want %q", in, got, want)
	}
	if got := lanCloneURL(want); got != want {
		t.Fatalf("already-normalised URL changed: %q", got)
	}
	if got := lanCloneURL("https://github.com/reallife-spark/demo.git"); got != "https://github.com/reallife-spark/demo.git" {
		t.Fatalf("non-Gitea URL changed: %q", got)
	}
}

func TestTargetOwnerSlug(t *testing.T) {
	for in, want := range map[string]string{"reallife-spark": "reallife-spark", "TuringCollegeSubmissions": "turingcollegesubmissions", "DSX_NVIDIA": "dsx_nvidia"} {
		if got := targetOwner(in); got != want {
			t.Errorf("targetOwner(%q) = %q, want %q", in, got, want)
		}
	}
}
