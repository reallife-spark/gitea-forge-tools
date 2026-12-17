# Design: read-only Gitea issue blockers query

## Intent

Triage needs to ask "what blocks this issue?" without risking creation of a dependency edge. Today `gitea-issue blocked-by` always requires `--other` and performs a mutation, so read-only checks use raw API calls. Add a dedicated read-only command.

## Goals

- `gitea-issue dependencies <owner/repo> <number>` prints the issues that block the target as JSON.
- The output includes enough state to filter open blockers (`number`, `state`, `title`, `repo` where available).
- Mutation commands `blocked-by` and `blocks` are unchanged.

## Non-goals

- No change to the dependency graph, no assignment, no label or state changes.
- No new dependency on a different SDK version; use the pinned `gitea.dev/sdk v1.5.2` `ListIssueDependencies` method.
- No change to the PR command surface.

## Constraints

- Token comes from `GITEA_TOKEN` or `gitea-cred gitea_token`; never printed or written to the repo.
- Output stays JSON on stdout, errors on stderr, matching the existing `gitea-issue` commands.
- RED-first TDD: a failing test must be observed before production code changes.
- The tools repo is already pushed to Gitea; new code stays uncommitted until the owner asks.

## Approaches

1. Separate `dependencies` command — chosen. It makes query and mutation distinct verbs, is non-breaking, and maps directly to `ListIssueDependencies`.
2. Overload `blocked-by` with no `--other` — rejected. The same verb would change from read-only to mutating based on a flag, which is easy to misuse in scripts.
3. Add `--dry-run` to `blocked-by` — rejected. It still conflates query and mutation and adds flag complexity without a clean listing path.

## Implementation outline

- Extend the issue-command usage string to include `dependencies`.
- Add a `case "issue dependencies"` branch that validates the issue number, calls `ListIssueDependencies` with default pagination, and prints the returned issues as JSON.
- Add a RED-first test in `internal/forge/issuepr_test.go` for the new dispatch, following the existing test style.
- Verify with `go test ./...`, `go vet ./...`, `go build ./...`, a live read-only call, and `git diff --check`.

## Left to the builder

- Exact JSON projection from the SDK issue objects; keep the full issue unless there is a concrete reason to trim it.
- Whether to document the command in the per-repo tracker docs during this change or defer it to the next docs pass.
