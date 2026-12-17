package forge

import (
	"context"
	"errors"
	"strings"
	"testing"

	gitea "gitea.dev/sdk"
)

func TestParseRepoArg(t *testing.T) {
	owner, repo, err := parseRepoArg("reallife-spark/home")
	if err != nil || owner != "reallife-spark" || repo != "home" {
		t.Fatalf("parseRepoArg = %q, %q, %v", owner, repo, err)
	}
	if _, _, err := parseRepoArg("home"); err == nil {
		t.Fatal("bare repo name should be rejected")
	}
	if _, _, err := parseRepoArg("a/b/c"); err == nil {
		t.Fatal("too many path segments should be rejected")
	}
}

func TestReorderArgsMovesFlagsBeforePositional(t *testing.T) {
	got := reorderArgs([]string{"reallife-spark/home", "--state", "all", "--label=needs-triage", "42"})
	want := []string{"--state", "all", "--label=needs-triage", "reallife-spark/home", "42"}
	if len(got) != len(want) {
		t.Fatalf("reorderArgs = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reorderArgs = %q, want %q", got, want)
		}
	}
}

func TestResolveLabelIDs(t *testing.T) {
	labels := []*gitea.Label{
		{ID: 7, Name: "needs-triage"},
		{ID: 11, Name: "priority: critical"},
	}
	ids, err := resolveLabelIDs(labels, []string{"needs-triage", "priority: critical"})
	if err != nil {
		t.Fatalf("resolveLabelIDs: %v", err)
	}
	if len(ids) != 2 || ids[0] != 7 || ids[1] != 11 {
		t.Fatalf("unexpected ids: %+v", ids)
	}
	if _, err := resolveLabelIDs(labels, []string{"missing"}); err == nil {
		t.Fatal("unknown label should fail")
	}
}

func TestIssueListTypeForKind(t *testing.T) {
	if got := issueListType("issue"); got != gitea.IssueTypeIssue {
		t.Fatalf("issue list type = %q", got)
	}
	if got := issueListType("pr"); got != gitea.IssueTypePull {
		t.Fatalf("pr list type = %q", got)
	}
}

func TestIssueStateType(t *testing.T) {
	if got := issueStateType("open"); got != gitea.StateOpen {
		t.Fatalf("open = %q", got)
	}
	if got := issueStateType("closed"); got != gitea.StateClosed {
		t.Fatalf("closed = %q", got)
	}
	if got := issueStateType("all"); got != gitea.StateAll {
		t.Fatalf("all = %q", got)
	}
	if _, err := issueState("unknown"); err == nil {
		t.Fatal("unknown state should fail")
	}
}

type fakeIssueDependencyLister struct {
	owner, repo string
	index       int64
	opts        gitea.ListIssueDependenciesOptions
	issues      []*gitea.Issue
	err         error
}

func (f *fakeIssueDependencyLister) ListIssueDependencies(_ context.Context, owner, repo string, index int64, opts gitea.ListIssueDependenciesOptions) ([]*gitea.Issue, *gitea.Response, error) {
	f.owner, f.repo, f.index, f.opts = owner, repo, index, opts
	return f.issues, nil, f.err
}

func TestListIssueDependenciesReturnsBlockers(t *testing.T) {
	fake := &fakeIssueDependencyLister{issues: []*gitea.Issue{
		{Index: 17, State: gitea.StateOpen, Title: "blocker"},
		{Index: 11, State: gitea.StateClosed, Title: "old blocker"},
	}}
	got, err := listIssueDependencies(context.Background(), fake, "reallife-spark", "home", 20)
	if err != nil {
		t.Fatalf("listIssueDependencies: %v", err)
	}
	if fake.owner != "reallife-spark" || fake.repo != "home" || fake.index != 20 {
		t.Fatalf("lister called with %q/%q#%d", fake.owner, fake.repo, fake.index)
	}
	if fake.opts.Page != -1 {
		t.Fatalf("pagination = %d, want -1 (all blockers)", fake.opts.Page)
	}
	if len(got) != 2 || got[0].Index != 17 || got[0].State != gitea.StateOpen || got[1].Index != 11 || got[1].State != gitea.StateClosed {
		t.Fatalf("unexpected blockers: %+v", got)
	}
}

func TestListIssueDependenciesPropagatesError(t *testing.T) {
	fake := &fakeIssueDependencyLister{err: errors.New("api down")}
	if _, err := listIssueDependencies(context.Background(), fake, "reallife-spark", "home", 20); err == nil || err.Error() != "api down" {
		t.Fatalf("error = %v, want api down", err)
	}
}

func TestListIssueDependenciesRejectsZeroIndex(t *testing.T) {
	fake := &fakeIssueDependencyLister{}
	if _, err := listIssueDependencies(context.Background(), fake, "reallife-spark", "home", 0); err == nil {
		t.Fatal("zero issue number should fail before calling the API")
	}
	if fake.owner != "" {
		t.Fatal("zero issue number must not call the lister")
	}
}

func TestIssueUsageIncludesDependencies(t *testing.T) {
	if !strings.Contains(usageExtra("issue"), "dependencies") {
		t.Fatalf("issue usage %q omits dependencies", usageExtra("issue"))
	}
}

func TestIssueHelpShowsDependencies(t *testing.T) {
	for _, helpArg := range []string{"--help", "-h", "help"} {
		err := RunIssuePR(context.Background(), "issue", []string{helpArg})
		if err == nil || !strings.Contains(err.Error(), "dependencies") {
			t.Fatalf("%s: error = %v, want usage with dependencies", helpArg, err)
		}
		if strings.Contains(err.Error(), "create|comment|create|comment") {
			t.Fatalf("%s: usage duplicates create|comment: %v", helpArg, err)
		}
	}
}

func TestIssueDependenciesRequiresNumber(t *testing.T) {
	// No token and no credential-store binary: dispatch validation must run
	// before client construction.
	t.Setenv("GITEA_TOKEN", "")
	t.Setenv("PATH", "")
	err := RunIssuePR(context.Background(), "issue", []string{"dependencies", "reallife-spark/home"})
	if err == nil || !strings.Contains(err.Error(), "dependencies requires an issue number") {
		t.Fatalf("error = %v, want missing-number error before client creation", err)
	}
}
