#!/usr/bin/env python3
"""Build the full GitHub-to-Gitea migration manifest from gh repo list output."""

import json
import subprocess
import sys
from pathlib import Path

OWNERS = [
    "reallife-spark",
    "mattpocock",
    "TuringCollegeSubmissions",
    "jasperan",
    "dsx-ai-factory",
]

LOCAL_PATHS = {
    "home": "/mnt/knowledge/home",
    "rls-ui": "/mnt/knowledge/rls-ui",
    "insite-out": "/mnt/knowledge/insite-out",
    "sparknet": "/mnt/knowledge/sparknet",
    "gospark": "/mnt/knowledge/sparknet/gospark",
    "goagx": "/mnt/knowledge/sparknet/goagx",
    "sparknet-peer": "/mnt/knowledge/sparknet/peer-node",
    "sparknet-master": "/mnt/knowledge/sparknet/master-node",
    "whisper": "/mnt/knowledge/whisper",
    "rls-mobile": "/mnt/knowledge/rls-mobile",
    "vrspark": "/mnt/knowledge/vrspark",
    "interview_app": "/mnt/knowledge/AIengin/06_Projects/interview-practice-app",
    "skills": "/mnt/knowledge/AIengin/_staging/vendor/mattpocock-skills",
    "ai-congress": "/mnt/knowledge/sparknet/master-node/ai-congress",
    "rmobil-AE.1.5": "/mnt/knowledge/AIengin/sprint/rmobil-AE.1.5",
}

# Indexed repos that gh repo list does not return for the active account.
INDEX_ONLY = [("TuringCollegeSubmissions", "rmobil-AE.1.5", True)]


def build_entry(owner, name, private, local_path=None):
    canonical = owner == "reallife-spark" and bool(local_path)
    target = owner.lower()
    skip = private and owner != "reallife-spark"
    entry = {
        "owner": owner,
        "name": name,
        "clone_addr": f"https://github.com/{owner}/{name}.git",
        "private": private,
        "description": "",
        "local_path": local_path or "",
        "canonical": canonical,
        "target_owner": target,
        "skip": skip,
    }
    if not canonical:
        # External owners are archive copies; code is enough for the daily forge.
        entry["archive_only"] = True
    if skip:
        entry["skip_reason"] = "private external repo not readable with current credentials"
    return entry


def list_repos(owner):
    out = subprocess.check_output(
        ["gh", "repo", "list", owner, "--limit", "1000", "--json", "nameWithOwner,isPrivate"],
        text=True,
    )
    for row in json.loads(out):
        name = row["nameWithOwner"].split("/", 1)[1]
        yield build_entry(owner, name, row["isPrivate"], LOCAL_PATHS.get(name))


def main():
    entries = []
    for owner in OWNERS:
        try:
            entries.extend(list_repos(owner))
        except subprocess.CalledProcessError as exc:
            print(f"warning: {owner} unreachable: {exc}", file=sys.stderr)
    listed = {(e["owner"], e["name"]) for e in entries}
    for owner, name, private in INDEX_ONLY:
        if (owner, name) not in listed:
            entries.append(build_entry(owner, name, private, LOCAL_PATHS.get(name)))
    if not any(e["name"] == "gitea-forge-tools" for e in entries):
        pending = build_entry("reallife-spark", "gitea-forge-tools", True, "/mnt/knowledge/gitea-forge-tools")
        pending["skip"] = True
        pending["skip_reason"] = "remote repos not created: publishing not authorised"
        entries.append(pending)
    entries.sort(key=lambda e: (e["owner"].lower(), e["name"].lower()))
    path = Path(__file__).resolve().parent.parent / "config" / "repos.json"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps({"repos": entries}, indent=2) + "\n")
    print(f"{len(entries)} repos -> {path}")


if __name__ == "__main__":
    main()
