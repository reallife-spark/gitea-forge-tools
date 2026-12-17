# Read-only Gitea issue blockers query Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `gitea-issue dependencies <owner/repo> <number>` as a read-only query for the issues blocking an issue.

**Architecture:** Keep the existing mutating `blocked-by` and `blocks` commands unchanged. Extract a tiny injectable helper around the pinned SDK's `IssuesService.ListIssueDependencies`, test it with a fake lister, then wire a new dispatch case that prints the returned issues as JSON.

**Tech Stack:** Go, `gitea.dev/sdk v1.5.2`, standard library `testing`.

**Spec:** `docs/superpowers/specs/2026-11-28-gitea-blockers-query-design.md`

## Global Constraints

- Token comes from `GITEA_TOKEN` or `gitea-cred gitea_token`; never print or write it.
- Output is JSON on stdout; errors go to stderr.
- No dependency or version changes to `go.mod`.
- RED-first TDD: watch each new test fail before writing production code.
- Do not commit unless the owner explicitly asks.

## Review Focus

- Missing issue number: must fail with a clear error, not call the API with index 0.
- API failure: must propagate the error, not print an empty list as success.
- Open vs closed blockers: must return the full SDK issue objects so callers can filter by `state`.
- Command discovery: usage text must mention `dependencies` so triage agents find the read-only path.
- Mutation safety: `blocked-by` and `blocks` must remain unchanged and still require `--other`.

---

### Task 1: Add the read-only dependencies command

**Files:**
- Modify: `/mnt/knowledge/gitea-forge-tools/internal/forge/issuepr.go`
- Test: `/mnt/knowledge/gitea-forge-tools/internal/forge/issuepr_test.go`

**Interfaces:**
- Consumes: `gitea.IssuesService.ListIssueDependencies(ctx, owner, repo string, index int64, opt gitea.ListIssueDependenciesOptions) ([]*gitea.Issue, *gitea.Response, error)` from the pinned SDK.
- Produces: `issueDependencyLister` interface with that method; `listIssueDependencies(ctx context.Context, lister issueDependencyLister, owner, repo string, index int64) ([]*gitea.Issue, error)`; dispatch case `issue dependencies`.

- [x] **Step 1: Write the failing tests**

Add to `issuepr_test.go`:

```go
type fakeIssueDependencyLister struct {
	owner, repo string
	index       int64
	issues      []*gitea.Issue
	err         error
}

func (f *fakeIssueDependencyLister) ListIssueDependencies(_ context.Context, owner, repo string, index int64, _ gitea.ListIssueDependenciesOptions) ([]*gitea.Issue, *gitea.Response, error) {
	f.owner, f.repo, f.index = owner, repo, index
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
	if len(got) != 2 || got[0].Index != 17 || got[1].State != gitea.StateClosed {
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
```

Add the needed imports (`context`, `errors`, `strings`).

- [x] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/forge -run 'TestListIssueDependencies|TestIssueUsageIncludesDependencies' -v`

Expected: compile failure because `listIssueDependencies` is undefined and `usageExtra("issue")` lacks `dependencies`.

- [x] **Step 3: Add the helper and usage entry**

In `issuepr.go`, define `issueDependencyLister` and `listIssueDependencies` next to the other issue helpers. The helper validates `index > 0`, calls `ListIssueDependencies` with `gitea.ListIssueDependenciesOptions{ListOptions: gitea.ListOptions{Page: -1}}` so no blockers are lost to pagination, and returns only the issues and error. Add `dependencies` to the issue `usageExtra` list and route `-h`/`--help`/`help` through a shared `usageError(kind)`. Do not alter `blocked-by` or `blocks`.

- [x] **Step 4: Run the focused tests to verify they pass**

Run: `go test ./internal/forge -run 'TestListIssueDependencies|TestIssueUsageIncludesDependencies' -v`

Expected: PASS.

- [x] **Step 5: Wire the dispatch case**

Add `case "issue dependencies"` before the mutation cases: require `index != 0`, call `listIssueDependencies(ctx, client.Issues, owner, repo, index)`, then `printJSON(issues)`. Leave the `issue blocks` / `issue blocked-by` case exactly as it is; verify with `git diff -- internal/forge/issuepr.go | grep -E '^[+-].*(CreateIssueBlocking|CreateIssueDependency)'` that no mutation line changed.

- [x] **Step 6: Run the full Go gates**

Run from `/mnt/knowledge/gitea-forge-tools`:

```bash
go test ./...
go vet ./...
go build ./...
git diff --check
```

Expected: all pass, no errors or warnings.

- [x] **Step 7: Live read-only check**

Run: `gitea-issue dependencies reallife-spark/rls-mobile 5`

Expected: JSON array (empty `[]` is valid) and issue `#5` remains open. Install the rebuilt binary to `~/.local/bin` first if the installed copy is stale.

- [x] **Step 8: Stop for owner decision**

Do not commit. Report the diff and verification results; the owner decides commit, push and any tracker-doc update.
