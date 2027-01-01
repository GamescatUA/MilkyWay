"""Update MW from upstream. Only the publish command writes to GitHub. This script never merges a PR."""
import argparse
import contextlib
import datetime
import io
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile

import collect_changelog as journal
import preflight
import review

REPO = "MilkyWaySS14/MilkyWay"
PREFIXES = ("update/upstream-", f"update/{preflight.LEGACY_REMOTE}-")
START = "<!-- mw-sync:start -->"
END = "<!-- mw-sync:end -->"
ENGINE = ("RobustToolbox", ".gitmodules", ".github/workflows/no-submodule-update.yml")


def git(*args):
    return journal.git(*args).strip()


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def ancestor(a, b):
    return git("merge-base", a, b) == a


def fetch(remote):
    ref = f"refs/remotes/{remote}/master"
    previous = git("for-each-ref", "--format=%(objectname)", ref)
    git("fetch", "--no-tags", "--no-recurse-submodules", remote, f"refs/heads/master:{ref}")
    tip = git("rev-parse", "--verify", ref)
    require(not previous or ancestor(previous, tip), f"Check the history of {remote}/master. The previous revision is no longer an ancestor.")
    return tip


def pending():
    prs = json.loads(preflight.read("gh", "pr", "list", "--repo", REPO, "--base", "master",
                                     "--state", "open", "--limit", "1000", "--json",
                                     "headRefName,url"))
    return [pr for pr in prs if pr["headRefName"].startswith(PREFIXES)]


def state_path():
    branch = git("branch", "--show-current")
    require(any(re.fullmatch(re.escape(prefix) + r"[0-9]{8}", branch) for prefix in PREFIXES),
            "Use the branch that prepare created.")
    return Path(git("rev-parse", "--git-path", f"mw-{branch.split('/')[-1]}.json"))


def clean():
    require(not git("status", "--porcelain", "--ignore-submodules=all"), "Use a clean worktree. Preserve your current changes.")
    for marker in ("MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply", "sequencer"):
        require(not Path(git("rev-parse", "--git-path", marker)).exists(), f"Git has an active operation. Check {marker}.")


def ownership(mw, upstream):
    bases = git("merge-base", "--all", mw, upstream).splitlines()
    require(len(bases) == 1, "Check the history. The branches must have one merge base.")
    old = bases[0]
    changed = git("diff", "--no-renames", "--name-only", old, mw, "--", *journal.UPSTREAM)
    require(not changed, f"Local edits affect these upstream journals. Check the edits before the merge.\n{changed}")
    require(journal.LOCAL in journal.files(mw), "The MW journal is missing.")
    require(not git("diff", "--name-only", old, upstream, "--", journal.LOCAL),
            "Upstream changed the MW journal. Review ownership before merging.")


def prepare(mw, upstream):
    clean()
    require(not git("status", "--porcelain"), "Check local changes to the submodules.")
    ownership(mw, upstream)
    branch = PREFIXES[0] + datetime.date.today().strftime("%Y%m%d")
    git("switch", "--no-track", "-c", branch, mw)
    result = subprocess.run(["git", "-c", "rerere.enabled=true", "-c", "rerere.autoupdate=false",
                             "merge", "--no-ff", "--no-commit", upstream])
    require(git("rev-parse", "--verify", "MERGE_HEAD") == upstream, "Git did not start the expected merge.")
    conflicts = git("diff", "--name-only", "--diff-filter=U").splitlines()
    state_path().write_text(json.dumps(dict(mw=mw, upstream=upstream, conflicts=conflicts)), encoding="utf-8")
    if conflicts:
        print("Check each conflict. Check any resolution that Git reused. Stage each resolved file.", *conflicts, sep="\n")
        return 1
    result.check_returncode()
    print("Check the changes with git diff --cached. Then run finish.")
    return 0


def start(action):
    source = preflight.remotes()
    mw, upstream = fetch("origin"), fetch(source)
    print("MW", mw, "upstream", upstream, "MW-only / upstream-only", git("rev-list", "--left-right", "--count", f"{mw}...{upstream}"))
    if ancestor(upstream, mw):
        print("MW already contains the upstream revision.")
        return 0
    if action == "check":
        preview = subprocess.run(["git", "merge-tree", "--write-tree", "--name-only", mw, upstream])
        require(preview.returncode in (0, 1), "Git could not preview the merge.")
        return max(preview.returncode, journal.collect(mw, upstream))
    preflight.check(False)
    existing = pending()
    require(not existing, f"Check the existing PRs.\n{existing}")
    branches = git("ls-remote", "--heads", "origin", *(f"refs/heads/{prefix}*" for prefix in PREFIXES))
    local = git("branch", "--list", "--no-merged", mw, *(prefix + "*" for prefix in PREFIXES))
    require(not branches and not local, f"Check the existing update branches.\n{branches}\n{local}")
    return prepare(mw, upstream)


def verify_tree(mw, upstream, tree):
    for owner, paths in ((mw, [journal.LOCAL]), (upstream, [*journal.UPSTREAM, *ENGINE])):
        changed = git("diff", "--name-only", "--no-renames", owner, tree, "--", *paths)
        require(not changed, f"The journal or engine files differ from {owner}.\n{changed}")
    engine = git("rev-parse", f"{tree}:RobustToolbox")
    require(engine in git("show", f"{tree}:{ENGINE[2]}"), "The engine revision differs from the revision in the workflow.")
    subprocess.run(["git", "diff", "--check", mw, tree], check=True)
    return engine


def finish(mw, upstream):
    preflight.check(False)
    require(git("rev-parse", "HEAD") == mw and git("rev-parse", "MERGE_HEAD") == upstream,
            "The merge parents differ from the saved revisions.")
    require(not git("ls-files", "-u"), "Resolve conflicts before you run finish.")
    require(not git("diff", "--name-only", "--ignore-submodules=all") and not git("ls-files", "--others", "--exclude-standard"),
            "Check the unstaged and untracked files.")
    verify_tree(mw, upstream, git("write-tree"))
    git("-c", "rerere.enabled=true", "-c", "rerere.autoupdate=false", "rerere")
    git("commit", "-m", f"Merge upstream master at {upstream} into MilkyWay")
    require(git("show", "-s", "--format=%P", "HEAD") == f"{mw} {upstream}", "The commit has incorrect parents.")


def render(mw, upstream, head, conflicts):
    engine = verify_tree(mw, upstream, head)
    require(ancestor(mw, head) and ancestor(upstream, head), "HEAD must contain both revisions.")
    merge = git("rev-list", "--first-parent", "--merges", "--reverse", f"{mw}..{head}").splitlines()
    require(merge and git("show", "-s", "--format=%P", merge[0]) == f"{mw} {upstream}", "The first merge has incorrect parents.")
    findings = review.main(mw, upstream, head)
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        issues = journal.collect(mw, upstream, head)
    digest, _, extra = output.getvalue().partition("\n### Для рев’ю перед публікацією\n")
    body = f"{START}\n## Оновлення з апстріму\n\n{digest.strip()}\n\n"
    if extra.strip():
        body += ("<details><summary>Коміти для окремого огляду</summary>\n\n"
                 + extra.strip() + "\n\n</details>\n\n")
    paths = ", ".join(f"\x60{journal.clean(p)}\x60" for p in conflicts) or "немає"
    body += (f"### Технічні деталі\n\n- База MW — {mw}\n- Ревізія апстріму — {upstream}\n"
             f"- Злиття — {merge[0]}\n- RobustToolbox — {engine}\n- Конфлікти — {paths}\n"
             f"- [Перевірки GitHub Actions](https://github.com/{REPO}/commit/{head}/checks)\n\n{END}")
    require(not re.search(r"(?im)^\s*(?::cl:|🆑|[-*]?\s*(?:add|remove|fix|tweak):)", body),
            "The digest contains a command for the MW journal.")
    return max(findings, issues), body


def replace_block(original, block):
    if START not in original and END not in original:
        return block + ("\n\n" + original if original else "")
    require(original.count(START) == original.count(END) == 1 and original.index(START) < original.index(END),
            "Check the start and end markers in the PR description.")
    return original[:original.index(START)] + block + original[original.index(END) + len(END):]


def publish(mw, head, block):
    preflight.check(True)
    require(fetch("origin") == mw, "MW advanced. Check the new base before publication.")
    branch = git("branch", "--show-current")
    existing = pending()
    require(not existing or (len(existing) == 1 and existing[0]["headRefName"] == branch),
            "Check the other open PRs for this update.")
    args = ["gh", "pr"]
    if existing:
        url = existing[0]["url"]
        info = json.loads(preflight.read(*args, "view", url, "--json", "body,isCrossRepository"))
        require(not info["isCrossRepository"], "The PR comes from a fork.")
        body = replace_block(info["body"], block)
        args.extend(["edit", url])
    else:
        body = block
        args.extend(["create", "--base", "master", "--head", branch, "--title",
                     f"Оновлення Milky Way від {datetime.datetime.strptime(branch[-8:], '%Y%m%d'):%d.%m.%Y}"])
    require(len(body) <= 65536, "Shorten the PR description to 65536 characters or fewer.")
    git("push", "origin", f"{head}:refs/heads/{branch}")
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / "body.md"
        path.write_text(body, encoding="utf-8")
        subprocess.run([*args, "--repo", REPO, "--body-file", path], check=True)


def watch():
    branch = git("branch", "--show-current")
    require(branch.startswith(PREFIXES), "Use the branch that prepare created.")
    args = ["gh", "pr", "view", branch, "--repo", REPO, "--json",
            "number,headRefOid,baseRefName,isCrossRepository,state,mergeStateStatus,url"]
    head = git("rev-parse", "HEAD")
    for step in ("before", "after"):
        info = json.loads(preflight.read(*args))
        require(info["headRefOid"] == head and info["baseRefName"] == "master"
                and not info["isCrossRepository"] and info["state"] == "OPEN",
                "Check the PR state, repository, base branch and HEAD.")
        if step == "before":
            subprocess.run(["gh", "pr", "checks", str(info["number"]), "--repo", REPO,
                            "--watch", "--interval", "45", "--fail-fast"], check=True)
    print(info["url"], info["mergeStateStatus"])
    return int(info["mergeStateStatus"] != "CLEAN")


def main(action):
    require(not git("rev-parse", "--show-prefix"), "Run this command from the repository root.")
    if action == "watch":
        return watch()
    if action in ("check", "prepare"):
        return start(action)
    state = json.loads(state_path().read_text(encoding="utf-8"))
    mw, upstream = state["mw"], state.get("upstream") or state[preflight.LEGACY_REMOTE]
    if action == "finish":
        finish(mw, upstream)
    clean()
    head = git("rev-parse", "HEAD")
    result, body = render(mw, upstream, head, state["conflicts"])
    print(body)
    if action == "publish":
        require(not result, "Resolve the findings before publication.")
        publish(mw, head, body)
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["check", "prepare", "finish", "report", "publish", "watch"])
    try:
        sys.exit(main(parser.parse_args().action))
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as error:
        sys.exit(f"Sync stopped: {error}")
