"""Read-only check for the MW maintainer's Git and publishing identities."""
import argparse
import re
import subprocess
import sys


def read(*cmd):
    return subprocess.check_output(cmd, encoding="utf-8").strip()


def remotes():
    for remote, repo in (("origin", "MilkyWaySS14/MilkyWay"), ("tp", "SpaceStationUA/Goob-Station")):
        for flags in ([], ["--push"]):
            url = read("git", "remote", "get-url", "--all", *flags, remote)
            if not re.fullmatch(r"(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)"
                                + re.escape(repo) + r"(?:\.git)?/?", url, re.I):
                raise ValueError(f"Unexpected or multiple {remote} URLs")


def check(publish):
    remotes()
    name = read("git", "config", "--local", "--get", "user.name")
    email = read("git", "config", "--local", "--get", "user.email")
    if not name or not email:
        raise ValueError("Configure local user.name and user.email")
    expected = f"{name} <{email}>"
    for role in ("AUTHOR", "COMMITTER"):
        if read("git", "var", f"GIT_{role}_IDENT").rsplit(" ", 2)[0] != expected:
            raise ValueError(f"Effective Git {role} differs from local configuration")
    if publish:
        login = read("git", "config", "--local", "--default", name, "--get", "mw.githubLogin")
        actual = read("gh", "api", "--hostname", "github.com", "user", "--jq", ".login")
        if actual.casefold() != login.casefold():
            raise ValueError("Unexpected GitHub CLI account")
        if read("git", "show", "-s", "--format=%an <%ae>%n%cn <%ce>", "HEAD").splitlines() != [expected] * 2:
            raise ValueError("HEAD author or committer differs from local configuration")
    print("Verified remotes and local identities" + (" plus HEAD and GitHub CLI" if publish else ""))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--publish", action="store_true")
    args = parser.parse_args()
    try:
        check(args.publish)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(f"Preflight stopped: {error}")
