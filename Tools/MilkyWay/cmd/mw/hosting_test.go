// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func releaseFixture(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	write("RobustToolbox/MSBuild/Robust.Engine.Version.props", "<Project><PropertyGroup><Version>297.0.4</Version></PropertyGroup></Project>")
	write("release/SS14.Server_linux-x64.zip", "server")
	write("release/SS14.Client.zip", "client")
	write("release/unrelated.zip", "ignore")
}

func TestRelease(t *testing.T) {
	releaseFixture(t)
	sha := strings.Repeat("a", 40)
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("wrong credentials")
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/manifest":
			switch len(calls) {
			case 1:
				w.WriteHeader(404)
			case 6:
				fmt.Fprint(w, `{"builds":{}}`)
			default:
				fmt.Fprintf(w, `{"builds":{"%s":{}}}`, sha)
			}
		case "/publish/start", "/publish/finish":
			var data map[string]string
			if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data["version"] != sha || (r.URL.Path == "/publish/start" && data["engineVersion"] != "297.0.4") {
				t.Errorf("metadata %v", data)
			}
		case "/publish/file":
			name := r.Header.Get("Robust-Cdn-Publish-File")
			data, err := io.ReadAll(r.Body)
			expected := map[string]string{"SS14.Server_linux-x64.zip": "server", "SS14.Client.zip": "client"}
			if err != nil || expected[name] != string(data) || r.Header.Get("Robust-Cdn-Publish-Version") != sha || r.ContentLength != int64(len(data)) {
				t.Errorf("archive %s", name)
			}
			calls[len(calls)-1] += " " + name
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	p := publisher{server.URL + "/", "test", sha}
	var out bytes.Buffer
	p.upload(&out, time.Millisecond, time.Second)
	p.upload(&out, time.Millisecond, time.Second)
	contains(t, out.String(), "Published "+sha, "Already published "+sha)
	want := "GET /manifest,POST /publish/start,POST /publish/file SS14.Server_linux-x64.zip,POST /publish/file SS14.Client.zip,POST /publish/finish,GET /manifest,GET /manifest,GET /manifest"
	if got := strings.Join(calls, ","); got != want {
		t.Fatal(got)
	}
}

func TestReleaseFailure(t *testing.T) {
	for _, test := range []struct{ name, failAt, want string }{
		{"authorization", "/manifest", "403"},
		{"archive", "/publish/file", "403"},
		{"ingest", "", "Timed out"},
	} {
		t.Run(test.name, func(t *testing.T) {
			releaseFixture(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == test.failAt {
					w.WriteHeader(403)
					return
				}
				if r.URL.Path == "/manifest" {
					fmt.Fprint(w, `{"builds":{}}`)
				}
				if r.URL.Path == "/publish/finish" && test.failAt != "" {
					t.Error("finished an unsuccessful upload")
				}
			}))
			defer server.Close()
			p := publisher{server.URL + "/", "test", strings.Repeat("b", 40)}
			expectFailure(t, test.want, func() { p.upload(io.Discard, 0, 0) })
		})
	}
}

func TestServerCommands(t *testing.T) {
	sha := strings.Repeat("a", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, `{"name":"MW","round_id":8,"players":2,"build":{"fork_id":"milkyway","version":"abc","engine_version":"1.2.3"}}`)
			return
		}
		user, password, ok := r.BasicAuth()
		if !ok || user != "milkyway" || password != "test" || r.Method != "POST" {
			t.Error("unexpected request")
		}
		if r.URL.Path != "/update" && r.URL.RequestURI() != "/revert?immediate=false&version="+sha {
			t.Error(r.URL)
		}
	}))
	defer server.Close()
	var out bytes.Buffer
	showGame(&out, server.URL)
	contains(t, out.String(), "round 8, players 2", "version abc")
	for _, args := range [][]string{{"update"}, {"rollback", sha}} {
		notifyWatchdog(server.URL+"/", watchdogPath(args), "test")
	}
	c := cli{out: io.Discard}
	for _, args := range [][]string{{"server", "rollback"}, {"server", "rollback", "bad"}, {"server", "update", "now"}, {"server", "backup"}, {"publish", "extra"}} {
		if c.run(args) != 2 {
			t.Fatal(args)
		}
	}
}

func TestInstanceBackup(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("requires sqlite3")
	}
	root := t.TempDir()
	src, dst := filepath.Join(root, "game"), filepath.Join(root, "backup")
	write(filepath.Join(src, "config.toml"), "[game]")
	write(filepath.Join(src, "data", "logs", "file"), "record")
	db := filepath.Join(src, "data", "preferences.db")
	output(exec.Command("sqlite3", db, "create table example(id integer); insert into example values(42);"), false)
	backupInstance(src, dst)
	result, _ := output(exec.Command("sqlite3", filepath.Join(dst, "data", "preferences.db"), "select id from example;"), false)
	if strings.TrimSpace(result) != "42" {
		t.Fatal(result)
	}
	for _, name := range []string{"config.toml", "data/logs/file"} {
		if _, err := os.Stat(filepath.Join(dst, name)); err != nil {
			t.Fatal(err)
		}
	}
	expectFailure(t, "exist", func() { backupInstance(src, dst) })
}
