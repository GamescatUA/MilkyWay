#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
umask 077

if [[ $EUID != 0 || $# != 3 || ! $1 =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]+$ ]]; then
    echo "Usage: sudo bash install.sh cdn.example.org CDN_PUBLISH_DIR WATCHDOG_PUBLISH_DIR" >&2
    exit 1
fi

templates=$(cd "$(dirname "$0")" && pwd)
root=/srv/milkyway
units=/etc/systemd/system
for path in "$root" /etc/milkyway "$units"/milkyway-{cdn,watchdog}.service; do
    if [[ -e "$path" || -L "$path" ]]; then
        echo "Existing installation at $path. Refusing to overwrite it." >&2
        exit 1
    fi
done

test -x /usr/bin/dotnet
test -f "$2/Robust.Cdn.dll"
test -f "$3/SS14.Watchdog.dll"
command -v openssl >/dev/null
for account in mw-game mw-cdn; do
    if ! id "$account" >/dev/null 2>&1; then
        useradd --system --user-group --no-create-home --shell /usr/sbin/nologin "$account"
    fi
done

install -d -m 755 "$root"
install -d -m 700 /etc/milkyway
install -d -m 700 -o mw-cdn "$root/cdn" "$root/cdn/builds"
install -d -m 700 -o mw-game "$root/watchdog" "$root/watchdog/instances" "$root/watchdog/instances/milkyway"
cp -R "$2" "$root/cdn/bin"
cp -R "$3" "$root/watchdog/bin"
chmod -R a+rX "$root/cdn/bin" "$root/watchdog/bin"
sed "s|https://cdn.example.org/|https://$1/|" "$templates/cdn/appsettings.Production.json" > "$root/cdn/appsettings.Production.json"
chown mw-cdn "$root/cdn/appsettings.Production.json"
install -m 600 -o mw-game "$templates/watchdog/appsettings.yml" "$root/watchdog/appsettings.yml"

publish=$(openssl rand -hex 32)
watchdog=$(openssl rand -hex 32)
printf '%s' "$watchdog" > "$root/watchdog/token"
chown mw-game "$root/watchdog/token"
{
    printf 'Manifest__Forks__milkyway__UpdateToken=%s\n' "$publish"
    printf 'Manifest__Forks__milkyway__NotifyWatchdogs__0__ApiToken=%s\n' "$watchdog"
} > /etc/milkyway/cdn.env

install -m 644 "$templates"/milkyway-{cdn,watchdog}.service "$units/"
systemctl daemon-reload
echo "Services installed and stopped. Configure HTTPS and SSH before the first publish."
