// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	serverRoot   = "/srv/milkyway"
	watchdogRoot = serverRoot + "/watchdog"
	instance     = watchdogRoot + "/instances/milkyway"
	serverUsage  = `mw publish                         Publish the GitHub Actions release over SSH.
mw server install DOMAIN CDN_DIR WATCHDOG_DIR
mw server status                  Show the live game status and build.
mw server update                  Ask Watchdog to check for a new build.
mw server backup DIRECTORY        Save the instance config and SQLite data.
mw server rollback SHA            Request a build at the next restart.`
)

func (c cli) server(args []string) {
	require(len(args) > 0, serverUsage)
	switch args[0] {
	case "install":
		require(len(args) == 4, serverUsage)
		installServer(args[1], args[2], args[3])
		fmt.Fprintln(c.out, "Installed. Both services remain stopped.")
	case "status":
		require(len(args) == 1, serverUsage)
		for _, path := range []string{"status", "info"} {
			showGame(c.out, "http://127.0.0.1:1212/"+path)
		}
	case "backup":
		require(len(args) == 2, serverUsage)
		backupInstance(instance, args[1])
		fmt.Fprintln(c.out, "Saved", args[1])
	case "rollback", "update":
		path := watchdogPath(args)
		token, err := os.ReadFile(watchdogRoot + "/token")
		check(err)
		notifyWatchdog("http://127.0.0.1:5000/instances/milkyway/", path, strings.TrimSpace(string(token)))
		fmt.Fprintln(c.out, "Watchdog accepted the request. Check the game version after restart.")
	default:
		require(false, serverUsage)
	}
}

func showGame(out io.Writer, url string) {
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Get(url)
	check(err)
	defer resp.Body.Close()
	require(resp.StatusCode == 200, url+": "+resp.Status)
	var data struct {
		Name    string
		Players int
		RoundID int `json:"round_id"`
		Build   *struct {
			ForkID  string `json:"fork_id"`
			Version string
			Engine  string `json:"engine_version"`
		}
	}
	check(json.NewDecoder(resp.Body).Decode(&data))
	if data.Name != "" {
		fmt.Fprintf(out, "%s — round %d, players %d\n", data.Name, data.RoundID, data.Players)
	}
	if b := data.Build; b != nil {
		fmt.Fprintf(out, "Fork %s, version %s, engine %s\n", b.ForkID, b.Version, b.Engine)
	}
}

func watchdogPath(args []string) string {
	if len(args) == 1 && args[0] == "update" {
		return "update"
	}
	require(len(args) == 2 && args[0] == "rollback" && revisionPattern.MatchString(args[1]), serverUsage)
	return "revert?immediate=false&version=" + args[1]
}

func notifyWatchdog(base, path, token string) {
	require(token != "", "Empty Watchdog token.")
	req, err := http.NewRequest("POST", base+path, nil)
	check(err)
	req.SetBasicAuth("milkyway", token)
	resp, err := localHTTP.Do(req)
	check(err)
	defer resp.Body.Close()
	require(resp.StatusCode == 200, "Watchdog: "+resp.Status)
}

func backupInstance(src, dest string) {
	database := filepath.Join(src, "data", "preferences.db")
	info, err := os.Stat(database)
	check(err)
	require(info.Mode().IsRegular() && info.Size() > 0, "Expected a populated SQLite database.")
	_, err = exec.LookPath("sqlite3")
	check(err)
	target, err := filepath.Abs(dest)
	check(err)
	require(!strings.HasPrefix(target+string(os.PathSeparator), src+string(os.PathSeparator)), "Choose a directory outside the instance.")
	check(os.Mkdir(target, 0700))
	check(os.Mkdir(filepath.Join(target, "data"), 0700))
	// Copy only the live SQLite snapshot, never the transient journal or WAL files.
	check(exec.Command("cp", "--", filepath.Join(src, "config.toml"), target).Run())
	entries, err := os.ReadDir(filepath.Join(src, "data"))
	check(err)
	for _, entry := range entries {
		if entry.Name() == "preferences.db" || strings.HasPrefix(entry.Name(), "preferences.db-") {
			continue
		}
		check(exec.Command("cp", "-a", "--", filepath.Join(src, "data", entry.Name()), filepath.Join(target, "data")).Run())
	}
	cmd := exec.Command("sqlite3", "-readonly", database, ".backup preferences.db")
	cmd.Dir = filepath.Join(target, "data")
	output(cmd, false)
	result, _ := output(exec.Command("sqlite3", "-readonly", filepath.Join(cmd.Dir, "preferences.db"), "PRAGMA integrity_check;"), false)
	require(strings.TrimSpace(result) == "ok", "SQLite integrity check failed.")
}
