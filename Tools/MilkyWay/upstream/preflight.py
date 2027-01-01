"""Check the Git remotes and the identity of the author. Check the GitHub account before publication."""
import argparse
import re
import subprocess
import sys


def read(*cmd):
    return subprocess.check_output(cmd, encoding="utf-8").strip()


UPSTREAM_REPO = "SpaceStationUA/Goob-Station"
LEGACY_REMOTE = "tp"


def remotes():
    names = read("git", "remote").splitlines()
    source = "upstream" if "upstream" in names else LEGACY_REMOTE
    if source not in names:
        raise ValueError(f"Add the upstream remote for {UPSTREAM_REPO}.")
    for remote, repo in (("origin", "MilkyWaySS14/MilkyWay"), (source, UPSTREAM_REPO)):
        for flags in ([], ["--push"]):
            url = read("git", "remote", "get-url", "--all", *flags, remote)
            if not re.fullmatch(r"(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)"
                                + re.escape(repo) + r"(?:\.git)?/?", url, re.I):
                raise ValueError(f"Check the URLs for {remote}. Each URL must refer to {repo}.")
    return source


def check(publish):
    remotes()
    name = read("git", "config", "--local", "--get", "user.name")
    email = read("git", "config", "--local", "--get", "user.email")
    if not name or not email:
        raise ValueError("Set user.name and user.email in the local Git configuration.")
    expected = f"{name} <{email}>"
    for role in ("AUTHOR", "COMMITTER"):
        if read("git", "var", f"GIT_{role}_IDENT").rsplit(" ", 2)[0] != expected:
            raise ValueError(f"The Git {role} identity differs from the local Git configuration.")
    if publish:
        login = read("git", "config", "--local", "--default", name, "--get", "mw.githubLogin")
        actual = read("gh", "api", "--hostname", "github.com", "user", "--jq", ".login")
        if actual.casefold() != login.casefold():
            raise ValueError("The GitHub CLI account differs from the expected account.")
        if read("git", "show", "-s", "--format=%an <%ae>%n%cn <%ce>", "HEAD").splitlines() != [expected] * 2:
            raise ValueError("The author or committer of HEAD differs from the local Git configuration.")
    print("The remotes and Git identities match.")
    if publish:
        print("HEAD and the GitHub account match the local settings.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--publish", action="store_true")
    args = parser.parse_args()
    try:
        check(args.publish)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(f"Preflight stopped: {error}")
