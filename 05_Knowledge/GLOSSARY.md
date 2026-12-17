# Domain glossary

**Dev forge**: the Gitea instance on `vmx` that is the master remote for local repos. _Avoid_: calling GitHub the daily forge.

**Secondary mirror**: the GitHub remote kept for archive and upstream compatibility. _Avoid_: pushing to it before Gitea.

**Migration manifest**: JSON list of repositories with source URL, target owner and local path used by `forge-migrate`. _Avoid_: treating it as a credential store.

**Canonical repo**: a `reallife-spark` repo whose local `origin` points at the Gitea LAN URL. _Avoid_: setting archive copies as canonical.
