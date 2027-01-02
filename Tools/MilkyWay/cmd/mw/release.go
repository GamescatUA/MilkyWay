// SPDX-FileCopyrightText: 2024 Pieter-Jan Briers <pieterjan.briers+git@gmail.com>
// SPDX-FileCopyrightText: 2024 Piras314 <p1r4s@proton.me>
// SPDX-FileCopyrightText: 2025 Aiden <28298836+Aidenkrz@users.noreply.github.com>
// SPDX-FileCopyrightText: 2025 Aiden <aiden@djkraz.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var revisionPattern = regexp.MustCompile("^[a-f0-9]{40}$")

func setting(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	require(v != "", "Missing "+key)
	return v
}

func (c cli) release() {
	version := setting("GITHUB_SHA")
	require(revisionPattern.MatchString(version), "Expected a full Git commit SHA.")
	token := setting("PUBLISH_TOKEN")
	host := setting("PUBLISH_SSH_HOST")
	port := setting("PUBLISH_SSH_PORT")
	require(regexp.MustCompile("^[A-Za-z0-9.-]+$").MatchString(host), "Invalid SSH host.")
	require(regexp.MustCompile("^[0-9]{1,5}$").MatchString(port), "Invalid SSH port.")
	dir, err := os.MkdirTemp("", "mw-ssh-")
	check(err)
	defer os.RemoveAll(dir)
	key, hosts, socket := filepath.Join(dir, "key"), filepath.Join(dir, "hosts"), filepath.Join(dir, "socket")
	check(os.WriteFile(key, []byte(setting("PUBLISH_SSH_KEY")+"\n"), 0600))
	check(os.WriteFile(hosts, []byte(setting("PUBLISH_SSH_KNOWN_HOSTS")+"\n"+os.Getenv("PUBLISH_SSH_EXTRA_KNOWN_HOSTS")+"\n"), 0600))
	target := "ss14-publish@" + host
	cmd := exec.Command("ssh", "-fNM", "-S", socket, "-i", key, "-p", port,
		"-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "ExitOnForwardFailure=yes",
		"-o", "StrictHostKeyChecking=yes", "-o", "UserKnownHostsFile="+hosts,
		"-L", "127.0.0.1:27691:127.0.0.1:27691", target)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	defer exec.Command("ssh", "-S", socket, "-O", "exit", target).Run()
	p := publisher{"http://127.0.0.1:27691/fork/milkyway/", token, version}
	p.upload(c.out, 10*time.Second, 10*time.Minute)
}

type publisher struct {
	base, token, version string
}

var localHTTP = &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (p publisher) request(method, path string, body io.Reader) *http.Request {
	req, err := http.NewRequest(method, p.base+path, body)
	check(err)
	req.Header.Set("Authorization", "Bearer "+p.token)
	return req
}

func (p publisher) available() bool {
	resp, err := localHTTP.Do(p.request("GET", "manifest", nil))
	check(err)
	defer resp.Body.Close()
	// A new fork has no cached manifest before its first publication.
	if resp.StatusCode == 404 {
		return false
	}
	require(resp.StatusCode == 200, "CDN manifest: "+resp.Status)
	var m struct{ Builds map[string]json.RawMessage }
	check(json.NewDecoder(resp.Body).Decode(&m))
	require(m.Builds != nil, "Missing builds in CDN manifest.")
	_, ok := m.Builds[p.version]
	return ok
}

func sendUpload(req *http.Request) {
	resp, err := localHTTP.Do(req)
	check(err)
	defer resp.Body.Close()
	require(resp.StatusCode >= 200 && resp.StatusCode < 300, req.URL.Path+": "+resp.Status)
}

func (p publisher) metadata(step string, data map[string]string) {
	data["version"] = p.version
	b, err := json.Marshal(data)
	check(err)
	req := p.request("POST", "publish/"+step, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	sendUpload(req)
}

func (p publisher) upload(out io.Writer, interval, limit time.Duration) {
	if p.available() {
		fmt.Fprintln(out, "Already published", p.version)
		return
	}
	props, err := os.ReadFile("RobustToolbox/MSBuild/Robust.Engine.Version.props")
	check(err)
	var project struct {
		Version string `xml:"PropertyGroup>Version"`
	}
	check(xml.Unmarshal(props, &project))
	engine := strings.TrimSpace(project.Version)
	require(regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(engine), "Invalid engine version.")
	var files []*os.File
	for _, name := range []string{"SS14.Server_linux-x64.zip", "SS14.Client.zip"} {
		f, err := os.Open(filepath.Join("release", name))
		check(err)
		defer f.Close()
		info, err := f.Stat()
		check(err)
		require(info.Mode().IsRegular() && info.Size() > 0, "Invalid archive: "+name)
		files = append(files, f)
	}
	p.metadata("start", map[string]string{"engineVersion": engine})
	for _, f := range files {
		info, err := f.Stat()
		check(err)
		req := p.request("POST", "publish/file", io.LimitReader(f, info.Size()))
		req.ContentLength = info.Size()
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("Robust-Cdn-Publish-File", filepath.Base(f.Name()))
		req.Header.Set("Robust-Cdn-Publish-Version", p.version)
		sendUpload(req)
	}
	p.metadata("finish", map[string]string{})
	deadline := time.Now().Add(limit)
	for !p.available() {
		require(time.Now().Before(deadline), "Timed out waiting for "+p.version+" in the CDN manifest.")
		time.Sleep(interval)
	}
	fmt.Fprintln(out, "Published", p.version)
}
