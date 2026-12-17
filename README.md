# gitea-forge-tools

Go tooling for the Gitea-first workflow: Gitea on `vmx` is the master `origin`. GitHub is a private archive and a push target only when explicitly requested (`--github`).

This is a minimal-spine repo registered in Home's `00_System/gitea-index.md`. Code, manifests and tests live here; cross-repo rules stay in Home.

## Tools

- `forge-migrate` — copies GitHub repos into Gitea using the official `gitea.dev/sdk` service API and writes a JSON report.
- `forge-newrepo` — creates the Gitea repo for a new `/mnt/knowledge` unit and sets `origin`. Pass `--github` to also create the GitHub mirror (mirrors are private by default, invitation-only; `--public` is refused for GitHub mirrors per ADR 0009).
- `gh-commit` / `gh-push` — GitHub CLI extensions (`gh commit`, `gh push`) for the daily commit and Gitea-only push flow. `gh push --github` opts in to the mirror push.

## SDK

- Module: `gitea.dev/sdk` v1.5.2 (published 2026-11-21), source `https://gitea.com/gitea/go-sdk`.
- Requires Go >= 1.26 and Gitea >= 1.11.
- The old `code.gitea.io/sdk/gitea` path is not used for new code.
- Prefer service-based calls such as `client.Repositories.MigrateRepo(...)` over deprecated wrapper methods.

## Local setup

```bash
go mod download
go build ./...
go test ./...
```

Credentials are supplied by environment (`GITEA_TOKEN`, `GH_TOKEN`) and are never stored in this repo or in Home. Default Gitea URL is `http://10.66.0.3:10009/` (the forge listens on WireGuard only since 2026-12-10, so the LAN address no longer answers); override with `GITEA_URL`.

## Operator credentials

The operator keeps a GPG-encrypted store at `~/.local/state/gitea-forge/credentials.gpg`, decrypted by gpg-agent. `gitea-cred <field>` reads one field (`admin_user`, `admin_email`, `admin_password`, `gitea_token`, `gh_token`) without printing the store. Never paste token values into vault files, issues or chat.

For git over the WireGuard link, `~/.local/bin/gitea-git-credential` is registered as a host-specific git credential helper for `http://10.66.0.3:10009`. It reads `gitea-cred gitea_token` on demand and never persists a token in a git credential store.

## Migration notes

- Gitea 28 skips issue, label, milestone, pull-request and release import when `mirror: true` is sent to `/api/v1/repos/migrate`. `forge-migrate` therefore uses `mirror: false`; Gitea remains canonical because local `origin` is switched to the Gitea URL. Since ADR 0009 there is no automatic GitHub push or pull: the `github` remote is used only by an explicit `gh push --github`.
- Manifest entries with `archive_only: true` (all non-`reallife-spark` owners) import code and LFS only. Full issue/PR/release metadata is reserved for canonical repos; a single external repo with hundreds of PRs otherwise stalled the queue for minutes. This is recorded as an explicit archive-copy decision, not a partial migration of canonical repos.
- Private destination repos need git credentials for the head-parity check. Supply them through a temporary `credential.helper=store --file=<0600 file>` (URL-per-line format) or the host helper above; do not embed tokens in URLs that may be logged.
- The public path `https://real-life.dev/gitea/` serves the UI only. nginx returns 403 for git smart-HTTP there; use the LAN URL for all git operations.
- Gitea's generated HTML URL includes the public `/gitea/` proxy prefix, but direct git HTTP over WireGuard is served at the root. `forge-newrepo` normalises the returned URL to `http://10.66.0.3:10009/<owner>/<repo>.git` before writing `origin`; Home's index declares the same form.
- `gitea-issue` and `gitea-pr` are the daily forge CLI for the skill layer. They always take an explicit `owner/repo`, print JSON, and read the token from `gitea-cred` unless `GITEA_TOKEN` is set. Examples: `gitea-issue list reallife-spark/home --state all`, `gitea-issue create <owner/repo> --title "..." --body-file <path> --label ready-for-agent`, `gitea-issue blocked-by <owner/repo> <child> --other <owner/repo>#<blocker>`, `gitea-pr create <owner/repo> --head <branch> --base main --title "..."`. GitHub is a private archive, not a filing surface or an automatic mirror.
.
