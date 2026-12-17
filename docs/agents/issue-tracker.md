# Issue tracker: Gitea

Issues and specs for `reallife-spark/gitea-forge-tools` live on the daily Gitea forge. Use `gitea-issue` and `gitea-pr`; the token is read from the encrypted credential store via `gitea-cred` and is never written to vault files.

- **Create**: `gitea-issue create reallife-spark/gitea-forge-tools --title "..." --body-file <path> --label ready-for-agent`
- **List / view**: `gitea-issue list reallife-spark/gitea-forge-tools --state open`, `gitea-issue view reallife-spark/gitea-forge-tools <number>`
- **Comment / label / close**: `gitea-issue comment`, `gitea-issue label`, `gitea-issue close`
- **Blocking**: `gitea-issue blocked-by reallife-spark/gitea-forge-tools <child> --other reallife-spark/gitea-forge-tools#<blocker>`
- **PRs**: `gitea-pr create`, `gitea-pr view`, `gitea-pr comment`, `gitea-pr merge`

GitHub (`github` remote) is the archive mirror. Do not file daily work there.
