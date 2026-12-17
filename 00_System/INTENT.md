# Intent

Invariants for this repo:

- Keep the minimal spine and the root symlinks resolving.
- Use `gitea.dev/sdk` service APIs; do not use the deprecated `code.gitea.io/sdk/gitea` path.
- Never place secrets, tokens or keys in files, logs or chat messages.
- Gitea is the canonical `origin`; GitHub is an opt-in mirror (`--github`), never an automatic push or pull target.
- Every repository migration must report success only after head comparison.
- Do not force-push, rebase or reset shared history.
