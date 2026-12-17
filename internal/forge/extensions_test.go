package forge

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type extensionEnv struct {
	dir       string
	logPath   string
	gitDir    string
	scriptDir string
}

func newExtensionEnv(t *testing.T) extensionEnv {
	t.Helper()
	dir := t.TempDir()
	scripts, err := filepath.Abs(filepath.Join("..", "..", "bin"))
	if err != nil {
		t.Fatal(err)
	}
	e := extensionEnv{dir: dir, logPath: filepath.Join(dir, "git.log"), gitDir: filepath.Join(dir, "bin"), scriptDir: scripts}
	if err := os.MkdirAll(e.gitDir, 0o700); err != nil {
		t.Fatal(err)
	}
	fakeGit := `#!/bin/sh
printf '%s\n' "$*" >> "$FORGE_TEST_LOG"
case "$1" in
  rev-parse)
    if [ "$FORGE_TEST_OUTSIDE" = 1 ]; then exit 1; fi
    echo true; exit 0;;
  branch) echo "${FORGE_TEST_BRANCH:-main}"; exit 0;;
  remote)
    if [ "$2" = get-url ] && [ "$3" = github ]; then
      if [ "${FORGE_TEST_NO_GITHUB:-0}" = 1 ]; then exit 2; fi
      echo "${FORGE_TEST_GITHUB:-https://github.com/reallife-spark/demo.git}"; exit 0
    fi
    if [ "$2" = get-url ]; then echo "$FORGE_TEST_ORIGIN"; exit 0; fi
    exit 0;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(e.gitDir, "git"), []byte(fakeGit), 0o700); err != nil {
		t.Fatal(err)
	}
	fakeGH := `#!/bin/sh
# fake gh for gh-push visibility guard
if [ "${FORGE_TEST_NO_GH:-0}" = 1 ]; then exit 127; fi
if [ "$1" = "repo" ] && [ "$2" = "view" ]; then
  if [ "${FORGE_TEST_GH_FAIL:-0}" = 1 ]; then echo "auth required" >&2; exit 1; fi
  vis="${FORGE_TEST_GH_VISIBILITY:-PRIVATE}"
  for a in "$@"; do
    if [ "$a" = ".visibility" ]; then echo "$vis"; exit 0; fi
  done
  echo "{\"visibility\":\"$vis\"}"
  exit 0
fi
exit 0
`
	if err := os.WriteFile(filepath.Join(e.gitDir, "gh"), []byte(fakeGH), 0o700); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e extensionEnv) run(t *testing.T, script string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(filepath.Join(e.scriptDir, script), args...)
	cmd.Dir = e.dir
	cmd.Env = append(os.Environ(),
		"PATH="+e.gitDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FORGE_TEST_LOG="+e.logPath,
		"FORGE_TEST_ORIGIN=http://10.66.0.3:10009/reallife-spark/demo.git",
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (e extensionEnv) pushes(t *testing.T) string {
	t.Helper()
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(e.log(t)), "\n") {
		if strings.HasPrefix(line, "push ") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (e extensionEnv) log(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(e.logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(data)
}

func TestExtensionsExposeHelp(t *testing.T) {
	e := newExtensionEnv(t)
	for _, script := range []string{"gh-commit", "gh-push"} {
		out, err := e.run(t, script, "--help")
		if err != nil || !strings.Contains(out, "Usage:") {
			t.Fatalf("%s --help: err=%v out=%s", script, err, out)
		}
	}
}

func TestGHCommitStagesAndCommitsWithMessage(t *testing.T) {
	e := newExtensionEnv(t)
	if _, err := e.run(t, "gh-commit", "-m", "smoke"); err != nil {
		t.Fatalf("gh-commit: %v", err)
	}
	if got := e.log(t); !strings.Contains(got, "add -A\n") || !strings.Contains(got, "commit -m smoke\n") {
		t.Fatalf("unexpected git calls:\n%s", got)
	}
}

func TestGHCommitPassesAmendArgsWithoutAutoStage(t *testing.T) {
	e := newExtensionEnv(t)
	if _, err := e.run(t, "gh-commit", "--", "--amend", "--no-edit"); err != nil {
		t.Fatalf("gh-commit: %v", err)
	}
	got := e.log(t)
	if strings.Contains(got, "add -A") || !strings.Contains(got, "commit --amend --no-edit") {
		t.Fatalf("unexpected git calls:\n%s", got)
	}
}

func TestGHCommitRefusesOutsideWorkTree(t *testing.T) {
	e := newExtensionEnv(t)
	cmd := exec.Command(filepath.Join(e.scriptDir, "gh-commit"), "-m", "x")
	cmd.Dir = e.dir
	cmd.Env = append(os.Environ(), "PATH="+e.gitDir+string(os.PathListSeparator)+os.Getenv("PATH"), "FORGE_TEST_OUTSIDE=1", "FORGE_TEST_LOG="+e.logPath)
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "git work tree") {
		t.Fatalf("expected refusal, got err=%v out=%s", err, out)
	}
}

func TestGHPushDefaultsToGiteaOnly(t *testing.T) {
	e := newExtensionEnv(t)
	out, err := e.run(t, "gh-push")
	if err != nil {
		t.Fatalf("gh-push: %v", err)
	}
	if got := e.pushes(t); got != "push origin main" {
		t.Fatalf("unexpected pushes:\n%s", got)
	}
	if !strings.Contains(out, "10.66.0.3:10009") || strings.Contains(out, "github.com/reallife-spark") {
		t.Fatalf("only the Gitea URL should be printed: %s", out)
	}
}

func TestGHPushGithubIsOptIn(t *testing.T) {
	e := newExtensionEnv(t)
	out, err := e.run(t, "gh-push", "--github")
	if err != nil {
		t.Fatalf("gh-push --github: %v", err)
	}
	if got := e.pushes(t); got != "push origin main\npush github main" {
		t.Fatalf("unexpected push order:\n%s", got)
	}
	if !strings.Contains(out, "10.66.0.3:10009") || !strings.Contains(out, "github.com/reallife-spark") {
		t.Fatalf("URLs were not printed: %s", out)
	}
}

func TestGHPushGiteaOnlyAndExplicitBranch(t *testing.T) {
	e := newExtensionEnv(t)
	if _, err := e.run(t, "gh-push", "--gitea-only", "--branch", "dev"); err != nil {
		t.Fatalf("gh-push: %v", err)
	}
	if got := e.pushes(t); got != "push origin dev" {
		t.Fatalf("unexpected pushes:\n%s", got)
	}
}

func TestGHPushTagsGiteaOnlyByDefault(t *testing.T) {
	e := newExtensionEnv(t)
	if _, err := e.run(t, "gh-push", "--tags"); err != nil {
		t.Fatalf("gh-push: %v", err)
	}
	if got := e.pushes(t); got != "push origin main\npush origin --tags" {
		t.Fatalf("unexpected pushes:\n%s", got)
	}
}

func TestGHPushTagsBothRemotesWhenGithubOptedIn(t *testing.T) {
	e := newExtensionEnv(t)
	if _, err := e.run(t, "gh-push", "--github", "--tags"); err != nil {
		t.Fatalf("gh-push: %v", err)
	}
	if got := e.pushes(t); got != "push origin main\npush github main\npush origin --tags\npush github --tags" {
		t.Fatalf("unexpected pushes:\n%s", got)
	}
}

func TestGHPushRequiresGiteaOrigin(t *testing.T) {
	e := newExtensionEnv(t)
	cmd := exec.Command(filepath.Join(e.scriptDir, "gh-push"))
	cmd.Dir = e.dir
	cmd.Env = append(os.Environ(), "PATH="+e.gitDir+string(os.PathListSeparator)+os.Getenv("PATH"), "FORGE_TEST_ORIGIN=https://github.com/reallife-spark/demo.git", "FORGE_TEST_LOG="+e.logPath)
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "origin must be a Gitea") {
		t.Fatalf("expected refusal, got err=%v out=%s", err, out)
	}
	if e.pushes(t) != "" {
		t.Fatalf("push happened despite invalid origin:\n%s", e.log(t))
	}
}

func TestGHPushWarnsWhenGitHubRemoteMissing(t *testing.T) {
	e := newExtensionEnv(t)
	cmd := exec.Command(filepath.Join(e.scriptDir, "gh-push"), "--github")
	cmd.Dir = e.dir
	cmd.Env = append(os.Environ(), "PATH="+e.gitDir+string(os.PathListSeparator)+os.Getenv("PATH"), "FORGE_TEST_ORIGIN=http://10.66.0.3:10009/reallife-spark/demo.git", "FORGE_TEST_NO_GITHUB=1", "FORGE_TEST_LOG="+e.logPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("gh-push: %v: %s", err, out)
	}
	if !strings.Contains(string(out), "github remote absent") || e.pushes(t) != "push origin main" {
		t.Fatalf("unexpected result: out=%s log=%s", out, e.log(t))
	}
}
