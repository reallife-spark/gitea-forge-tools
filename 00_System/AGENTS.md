# Repository agent instructions

## Up

Cross-repo Home for the whole `/mnt/knowledge` set:

- Charter: `/mnt/knowledge/home/00_System/AGENTS.md`
- Registry row: `/mnt/knowledge/home/00_System/gitea-index.md` — `reallife-spark` → `gitea-forge-tools`
- Pointer doc: `/mnt/knowledge/home/05_Knowledge/docs/gitea-forge-tools.md`
- Vault routing: `/mnt/knowledge/home/00_System/vault-map.md`

Start here. This is a minimal-spine repo for Gitea forge tooling.

- `00_System/` — steering, purpose, navigation and log.
- `01_Inbox/`, `03_Sources/`, `04_Evergreen/`, `06_Projects/`, `07_Archives/` — spine directories kept for the Home pattern.
- `02_Daily/` — session records and active plan.
- `05_Knowledge/` — standing memory and [[GLOSSARY|domain glossary]]; `docs/` holds the tracker and
  superpowers plans, with no `docs/adr/` at this tier.

Canonical files live in their numbered directories; root names are relative symlinks. Keep them resolving.

## Tracker and domain

Minimal tier: issues live in `reallife-spark/home` and use Home's triage labels. Domain terms live in `05_Knowledge/GLOSSARY.md`; there is no `docs/adr/` at this tier.

## Working rules

- Go source stays here; cross-repo forge decisions stay in Home.
- Tests come before implementation. Run `go test ./...` and `go build ./...` before reporting done.
- Never write tokens, private keys or credential values into files in this repo or the vaults. Reference paths only.
- `origin` is the Gitea LAN URL; `github` is an opt-in mirror used only by `gh push --github`. Never force-push or rebase shared history.
