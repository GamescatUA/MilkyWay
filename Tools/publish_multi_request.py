#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2024 Pieter-Jan Briers <pieterjan.briers+git@gmail.com>
# SPDX-FileCopyrightText: 2024 Piras314 <p1r4s@proton.me>
# SPDX-FileCopyrightText: 2025 Aiden <28298836+Aidenkrz@users.noreply.github.com>
# SPDX-FileCopyrightText: 2025 Aiden <aiden@djkraz.com>
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import requests
import os
import re
import time  # MW: server updates
import xml.etree.ElementTree as ET
from typing import Iterable

PUBLISH_TOKEN = os.environ["PUBLISH_TOKEN"]
VERSION = os.environ["GITHUB_SHA"]

RELEASE_DIR = "release"

#
# CONFIGURATION PARAMETERS
# Forks should change these to publish to their own infrastructure.
#
# Pirate: require an explicit destination; never publish to another fork's CDN.
ROBUST_CDN_URL = os.environ["ROBUST_CDN_URL"].rstrip("/") + "/"
FORK_ID = os.environ["FORK_ID"]

# MW: server updates
def is_published(session: requests.Session) -> bool:
    manifest = session.get(f"{ROBUST_CDN_URL}fork/{FORK_ID}/manifest", timeout=30)
    if manifest.status_code == 404:
        # A new fork has no cached manifest until the first build is available.
        return False
    manifest.raise_for_status()
    return VERSION in manifest.json()["builds"]


def main():
    session = requests.Session()
    session.headers = {
        "Authorization": f"Bearer {PUBLISH_TOKEN}",
    }

    # Pirate: scheduled runs can revisit a commit that is already published.
    if is_published(session):  # MW: server updates
        print(f"Version {VERSION} is already published; skipping publish successfully.")
        return

    print(f"Starting publish on Robust.Cdn for version {VERSION}")

    data = {
        "version": VERSION,
        "engineVersion": get_engine_version(),
    }
    headers = {
        "Content-Type": "application/json"
    }
    resp = session.post(f"{ROBUST_CDN_URL}fork/{FORK_ID}/publish/start", json=data, headers=headers)
    resp.raise_for_status()
    print("Publish successfully started, adding files...")

    for file in get_files_to_publish():
        print(f"Publishing {file}")
        with open(file, "rb") as f:
            headers = {
                "Content-Type": "application/octet-stream",
                "Robust-Cdn-Publish-File": os.path.basename(file),
                "Robust-Cdn-Publish-Version": VERSION
            }
            resp = session.post(f"{ROBUST_CDN_URL}fork/{FORK_ID}/publish/file", data=f, headers=headers)

        resp.raise_for_status()

    print("Successfully pushed files, finishing publish...")

    data = {
        "version": VERSION
    }
    headers = {
        "Content-Type": "application/json"
    }
    resp = session.post(f"{ROBUST_CDN_URL}fork/{FORK_ID}/publish/finish", json=data, headers=headers)
    resp.raise_for_status()

    # MW: server updates. The CDN processes the uploaded files asynchronously.
    deadline = time.monotonic() + 600
    while not is_published(session):
        if time.monotonic() >= deadline:
            raise TimeoutError(f"Version {VERSION} did not appear in the CDN manifest")
        time.sleep(10)
    print(f"Version {VERSION} is available in the CDN manifest.")


def get_files_to_publish() -> Iterable[str]:
    for file in os.listdir(RELEASE_DIR):
        yield os.path.join(RELEASE_DIR, file)


def get_engine_version() -> str:
    # Pirate: the server fork has untagged commits. The launcher needs its upstream client version.
    props = ET.parse("RobustToolbox/MSBuild/Robust.Engine.Version.props")
    version = props.findtext("./PropertyGroup/Version", "").strip()
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        raise ValueError(f"Invalid RobustToolbox version {version!r}")
    return version


if __name__ == '__main__':
    main()
