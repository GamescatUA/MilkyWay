"""Read pinned Git objects and prepare Ukrainian review notes for a TP sync."""
import argparse
import collections
import functools
import html
import re
import subprocess
import sys

import yaml

ROOT = "Resources/Changelog/"
LOCAL = ROOT + "changelogMilkyWay.yml"
TP = ROOT + "changelogPirate.yml"
URL = "https://github.com/SpaceStationUA/Goob-Station"
UPSTREAM = {
    TP: ("TP", URL),
    ROOT + "GoobChangelog.yml": ("Goob", "https://github.com/Goob-Station/Goob-Station"),
    ROOT + "Changelog.yml": ("Ваніла", "https://github.com/space-wizards/space-station-14"),
}
TYPES = {"Add": "🆕 Нововведення", "Tweak": "🔄 Зміни", "Fix": "🐛 Виправлення",
         "Remove": "🗑️ Видалення"}
BOT = re.compile(r"Automated changelog - \(#(\d+)\)$")


def git(*args):
    return subprocess.check_output(["git", *args], encoding="utf-8")


@functools.cache
def files(ref):
    return {p for p in git("ls-tree", "-r", "--name-only", ref, "--", ROOT).splitlines()
            if p.endswith(".yml") and p.count("/") == 2}


def entries(ref, path):
    if path not in files(ref):
        return {}
    doc = yaml.load(git("show", f"{ref}:{path}"), Loader=getattr(yaml, "CSafeLoader", yaml.SafeLoader))
    result = {}
    for entry in doc["Entries"]:
        key = entry["id"]
        if key in result:
            raise ValueError(f"{path} @ {ref[:10]}: повтор ID {key}")
        result[key] = entry
    return result


def sources(span, path):
    # Attribute added IDs only when the introducing commit identifies a TP PR.
    patch = git("log", "--first-parent", "--reverse", "--diff-merges=first-parent",
                "--format=@@commit %H %s", "-U0", span, "--", path)
    result = {}
    for line in patch.splitlines():
        if line.startswith("@@commit "):
            _, sha, subject = line.split(" ", 2)
            match = BOT.fullmatch(subject) if path == TP else None
            source = (sha, match[1] if match else None)
        elif match := re.fullmatch(r"\+\s*(?:-\s+)?id:\s*(\d+)\s*", line):
            result[int(match[1])] = source
    return result


def link(sha, number):
    if number:
        return f"[TP #{number}]({URL}/pull/{number})"
    return f"[{sha[:10]}]({URL}/commit/{sha})"


def clean(text):
    value = html.escape(" ".join(str(text).split()), quote=False)
    value = re.sub(r"([\\\[\]!*_~\x60])", r"\\\1", value)
    return value.replace("@", "@\u200b").replace(":cl:", "📝").replace("🆑", "📝")


def collect(mw, tp, tip=None):
    bases = git("merge-base", "--all", mw, tp).splitlines()
    if len(bases) != 1:
        raise ValueError("Потрібна однозначна спільна база MW і TP")
    old, = bases
    span = f"{old}..{tp}"
    count = git("rev-list", "--count", span).strip()
    n = int(count)
    noun = "комітів"
    if not 11 <= n % 100 <= 14:
        if n % 10 == 1:
            noun = "коміт"
        elif 2 <= n % 10 <= 4:
            noun = "коміти"
    print(f"**{count} {noun} TP** · [Порівняння]({URL}/compare/{old}...{tp})")
    warnings = []
    if tip:
        for parent in (mw, tp):
            if git("merge-base", parent, tip).strip() != parent:
                raise ValueError("Результат не містить обох закріплених ревізій")
        if LOCAL not in files(mw):
            warnings.append("У базі MW ще немає окремого журналу. Перевірте базову ревізію.")
        if git("diff", "--name-only", mw, tip, "--", LOCAL):
            warnings.append("Змінено власний журнал MW. Звірте з базою MW.")
        # Compare whole files, including historical records outside this week's delta.
        for path in git("diff", "--no-renames", "--name-only", tp, tip, "--", *UPSTREAM).splitlines():
            warnings.append(f"{path} відрізняється від версії в TP. Перевірте перенесення записів.")
    else:
        print("Попередній огляд без перевірки результату злиття.")

    grouped = collections.defaultdict(dict)
    covered = set()
    changed = set(git("diff", "--name-only", "--no-renames", span, "--", ROOT).splitlines())
    for path in sorted(changed & (files(old) | files(tp))):
        if path == LOCAL:
            warnings.append("TP торкається власного журналу MW.")
            continue
        before, after = entries(old, path), entries(tp, path)
        current = entries(mw, path)
        merged = entries(tip, path) if tip else after
        origin = sources(span, path)
        for key in before:
            if after.get(key) != before[key]:
                warnings.append(f"{path} ID {key} змінено або вилучено у TP.")
        for key, entry in after.items():
            if key in before or current.get(key) == entry:
                continue
            if key in current:
                warnings.append(f"{path} ID {key} уже зайнятий у MW.")
            if merged.get(key) != entry:
                warnings.append(f"{path} ID {key} відсутній або змінений після злиття.")
                continue
            sha, number = origin.get(key, (None, None))
            if number:
                covered.add(number)
            ref = link(sha, number) if sha else f"[{path} #{key}]({URL}/blob/{tp}/{path})"
            label, repo = UPSTREAM.get(path, (path, URL))
            # A TP import commit is a fallback when the original PR is unknown.
            url = entry.get("url") or ""
            if re.fullmatch(re.escape(repo) + r"/pull/[0-9]+", url, re.IGNORECASE):
                ref = f"[{label} #{url.rsplit('/', 1)[1]}]({url})"
            elif path != TP:
                ref = f"{label} · {ref}"
            for change in entry["changes"]:
                message = clean(change["message"])
                if re.match(r"(?i)(add|remove|fix|tweak):", message):
                    message = message.replace(":", "&#58;", 1)
                group = TYPES.get(change["type"], "🔄 Зміни")
                credits = grouped[group].setdefault(message, [])
                credit = f"{clean(entry['author'])}, {ref}"
                if credit not in credits:
                    credits.append(credit)

    for group in TYPES.values():
        if grouped.get(group):
            print(f"\n### {group}\n")
            for message, credits in grouped[group].items():
                print(f"- {message} ({' · '.join(credits)})")
    if not grouped:
        print("\nНових підтверджених записів журналу немає.")
    if warnings:
        print("\n### Потребує перевірки\n")
        print(*("- " + w for w in warnings), sep="\n")

    remaining = []
    log = git("log", "--first-parent", "--reverse", "--format=%H%x00%s%x00%b%x00", span)
    fields = log.split("\0")
    for sha, subject, body in zip(fields[::3], fields[1::3], fields[2::3]):
        match = re.search(r"^Merge pull request #(\d+) | \(#(\d+)\)$", subject)
        number = (match[1] or match[2]) if match else None
        if BOT.fullmatch(subject) or number in covered:
            continue
        title = body.strip().splitlines()[0] if subject.startswith("Merge pull request") and body.strip() else subject
        remaining.append(f"- {link(sha.strip(), number)} {clean(title)}")
    if remaining:
        print("\n### Для рев’ю перед публікацією\n")
        print(*remaining, sep="\n")
    return int(bool(warnings))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mw_base")
    parser.add_argument("tp_tip")
    parser.add_argument("merge_tip", nargs="?")
    args = parser.parse_args()
    try:
        refs = [git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}").strip()
                for ref in vars(args).values() if ref]
        sys.exit(collect(*refs))
    except (OSError, ValueError, TypeError, KeyError, subprocess.CalledProcessError, yaml.YAMLError) as exc:
        print(f"Неповний огляд журналу: {exc}", file=sys.stderr)
        sys.exit(2)
