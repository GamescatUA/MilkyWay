// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const templates = "Tools/_MilkyWay/hosting"

func runTool(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	check(cmd.Run())
}

func newToken() string {
	var b [32]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func installServer(domain, cdn, watchdog string) {
	require(runtime.GOOS == "linux" && os.Geteuid() == 0, "Run the installer as root on Linux.")
	require(regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9.-]+$").MatchString(domain), "Invalid domain.")
	const units = "/etc/systemd/system/"
	const secrets = "/etc/milkyway"
	const cdnRoot = serverRoot + "/cdn"
	for _, path := range []string{serverRoot, secrets, units + "milkyway-cdn.service", units + "milkyway-watchdog.service"} {
		_, err := os.Lstat(path)
		require(os.IsNotExist(err), "Cannot install over "+path)
	}
	for _, file := range []string{"/usr/bin/dotnet", filepath.Join(cdn, "Robust.Cdn.dll"), filepath.Join(watchdog, "SS14.Watchdog.dll"), templates + "/watchdog/appsettings.yml", templates + "/milkyway-cdn.service", templates + "/milkyway-watchdog.service"} {
		info, err := os.Stat(file)
		check(err)
		require(info.Mode().IsRegular(), "Expected file: "+file)
	}
	cfg, err := os.ReadFile(templates + "/cdn/appsettings.Production.json")
	check(err)
	for _, user := range []string{"mw-cdn", "mw-game"} {
		if exec.Command("id", "-u", user).Run() != nil {
			runTool("useradd", "--system", "--user-group", "--no-create-home", "--shell", "/usr/sbin/nologin", user)
		}
	}
	check(os.Mkdir(serverRoot, 0755))
	check(os.Chmod(serverRoot, 0755))
	check(os.Mkdir(secrets, 0700))
	for _, pair := range []struct{ source, dir string }{{cdn, cdnRoot}, {watchdog, watchdogRoot}} {
		check(os.Mkdir(pair.dir, 0700))
		check(os.CopyFS(pair.dir+"/bin", os.DirFS(pair.source)))
		runTool("chmod", "-R", "a+rX", pair.dir+"/bin")
	}
	check(os.Mkdir(cdnRoot+"/builds", 0700))
	check(os.MkdirAll(instance, 0700))
	check(os.WriteFile(cdnRoot+"/appsettings.Production.json", []byte(strings.ReplaceAll(string(cfg), "https://cdn.example.org/", "https://"+domain+"/")), 0600))
	runTool("install", "-m", "600", templates+"/watchdog/appsettings.yml", watchdogRoot+"/appsettings.yml")
	token := newToken()
	check(os.WriteFile(watchdogRoot+"/token", []byte(token), 0600))
	env := fmt.Sprintf("Manifest__Forks__milkyway__UpdateToken=%s\nManifest__Forks__milkyway__NotifyWatchdogs__0__ApiToken=%s\n", newToken(), token)
	check(os.WriteFile(secrets+"/cdn.env", []byte(env), 0600))
	runTool("chown", "mw-cdn", cdnRoot+"/builds", cdnRoot+"/appsettings.Production.json", cdnRoot)
	runTool("chown", "mw-game", instance, watchdogRoot+"/instances", watchdogRoot+"/appsettings.yml", watchdogRoot+"/token", watchdogRoot)
	runTool("install", "-m", "644", templates+"/milkyway-cdn.service", templates+"/milkyway-watchdog.service", units)
	runTool("systemctl", "daemon-reload")
}
