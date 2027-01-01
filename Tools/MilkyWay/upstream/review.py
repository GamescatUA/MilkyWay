"""Compare lobby settings, file paths and Fluent keys in Git commits."""
import collections
import re
import subprocess
import sys

try:
    import yaml
except ImportError:
    print("The review requires PyYAML.", file=sys.stderr)
    sys.exit(2)


def git(*args):
    return subprocess.check_output(["git", *args], encoding="utf-8")


def grep(ref, pattern, paths, *options):
    result = subprocess.run(["git", "grep", *options, "-E", pattern, ref, "--", *paths],
                            stdout=subprocess.PIPE, encoding="utf-8")
    if result.returncode not in (0, 1):
        result.check_returncode()
    return result.stdout


def blobs(names):
    if not names:
        return
    if any("\n" in name for name in names):
        raise ValueError("A prototype path contains a newline.")
    data = subprocess.check_output(["git", "cat-file", "--batch"],
                                   input=("\n".join(names) + "\n").encode())
    pos = 0
    for name in names:
        end = data.index(b"\n", pos)
        _, kind, size = data[pos:end].split()
        if kind != b"blob":
            raise ValueError(name)
        pos = end + 1
        yield name, data[pos:pos + int(size)].decode("utf-8-sig")
        pos += int(size) + 1


def selected(ref):
    fields = {"gamePreset": "showInVote", "species": "roundStart"}
    flags = {field: set() for field in fields.values()}
    seen = set()
    paths = grep(ref, "(^|[^[:alnum:]_])(gamePreset|species)([^[:alnum:]_]|$)",
                 ["Resources/Prototypes/*.yml", "Resources/Prototypes/*.yaml"], "-l", "-z")
    for path, content in blobs(paths.split("\0")[:-1]):
        # Compose nodes only. SS14 custom tags must never construct Python objects.
        try:
            docs = list(yaml.compose_all(content, Loader=getattr(yaml, "CSafeLoader", yaml.SafeLoader)))
        except yaml.YAMLError as error:
            raise ValueError(f"{path}: {error}") from error
        for doc in docs:
            if doc is None:
                continue
            if not isinstance(doc, yaml.SequenceNode):
                raise ValueError(f"Expected a YAML sequence in {path}.")
            for item in doc.value:
                if not isinstance(item, yaml.MappingNode):
                    raise ValueError(f"Expected a YAML mapping in {path}.")
                pairs = [(k.value, v.value) for k, v in item.value]
                row = dict(pairs)
                kind = row.get("type")
                if kind not in fields:
                    continue
                field = fields[kind]
                name = row.get("id")
                value = row.get(field, "false" if kind == "gamePreset" else None)
                if (not name or (kind, name) in seen or len(row) != len(pairs)
                        or "parent" in row or "<<" in row or str(value).lower() not in ("true", "false")):
                    raise ValueError(f"Check the fields for {kind} {name} in {path}.")
                seen.add((kind, name))
                if value.lower() == "true":
                    flags[field].add(name)
    if {kind for kind, _ in seen} != set(fields):
        raise ValueError(f"Check the species and game presets at {ref}.")
    return flags


def duplicates(ref):
    rows = grep(ref, "^-?[A-Za-z][A-Za-z0-9_-]*[[:blank:]]*=", ["Resources/Locale/*.ftl"])
    counts = collections.Counter()
    for row in rows.splitlines():
        path, message = row.removeprefix(ref + ":").split(":", 1)
        counts[path, message.split("=", 1)[0].strip()] += 1
    return {key for key, count in counts.items() if count > 1}


def main(base, upstream, tip):
    def files(start, end):
        return set(git("diff", "--no-renames", "--name-only", "-z", start, end).split("\0")) - {""}

    common = git("merge-base", base, upstream).strip()
    print("Both branches changed these files since", common[:12])
    for path in sorted(files(common, upstream) & files(common, base)):
        print(" ", path)
    issues = duplicates(tip) - duplicates(base)
    for path, key in sorted(issues):
        print("The file contains a new duplicate Fluent key.", path, key)
    before, after = selected(base), selected(tip)
    for field, names in after.items():
        print(f"{field} ({len(names)}):", ", ".join(sorted(names)))
        print("  added:", sorted(names - before[field]), "removed:", sorted(before[field] - names))
    return int(bool(issues) or before != after)


if __name__ == "__main__":
    if len(sys.argv) != 4:
        print("Usage: python review.py MW_BASE UPSTREAM_TIP MERGE_TIP")
        sys.exit(2)
    try:
        result = main(*(git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}").strip()
                        for ref in sys.argv[1:]))
    except (OSError, ValueError, TypeError, subprocess.CalledProcessError) as error:
        print(f"Incomplete review: {error}", file=sys.stderr)
        sys.exit(2)
    sys.exit(result)
