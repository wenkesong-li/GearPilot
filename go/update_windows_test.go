//go:build gui && windows

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateVersionAndRedirect(t *testing.T) {
	for _, tc := range []struct {
		v            string
		valid, newer bool
	}{
		{"5.10.0", true, true}, {"5.1.1", true, true}, {"5.1.0", true, false}, {"4.99.1", true, false},
		{"5.2.0-beta", false, false}, {"05.4.0", false, false}, {"5.2", false, false}, {"6.0.0/../x", false, false},
	} {
		newer, err := compareVersion(tc.v, "5.1.0")
		if newer != tc.newer || (err == nil) != tc.valid {
			t.Error(tc.v, newer, err)
		}
	}
	for _, s := range []string{"http://release-assets.githubusercontent.com/a", "https://release-assets.githubusercontent.com.example.org/a", "https://user@objects.githubusercontent.com/a", "https://objects.githubusercontent.com:8443/a"} {
		u, _ := url.Parse(s)
		if allowReleaseRedirect(u) {
			t.Error(s)
		}
	}
}

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUpdateOfferAndIntegrity(t *testing.T) {
	const name = "GearPilot-6.0.0-windows-x64.zip"
	data := []byte("zip-data")
	sum := []byte(checksum(data) + "  " + name + "\n")
	asset := func(name string, data []byte) releaseAsset {
		return releaseAsset{Name: name, Size: int64(len(data)), Digest: "sha256:" + checksum(data)}
	}
	release := githubRelease{Tag: "v6.0.0", Notes: "new", Assets: []releaseAsset{asset(name, data), asset("SHA256SUMS.txt", sum)}}
	client := &http.Client{Transport: updateTransport(func(r *http.Request) (*http.Response, error) {
		var b []byte
		switch r.URL.String() {
		case latestURL:
			b, _ = json.Marshal(release)
		case releasesURL + "/download/v6.0.0/" + name:
			b = data
		case releasesURL + "/download/v6.0.0/SHA256SUMS.txt":
			b = sum
		default:
			t.Fatalf("unexpected URL %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), ContentLength: int64(len(b))}, nil
	})}
	ctx := context.Background()
	o, err := checkRelease(ctx, client, "5.1.0", "zip")
	if err != nil || o.Package.Name != name || o.Notes != "new" {
		t.Fatal(o, err)
	}
	if _, err := checkRelease(ctx, client, "5.1.0", "msi"); err == nil {
		t.Fatal("offered ZIP to MSI installation")
	}
	if same, err := checkRelease(ctx, client, "6.0.0", "zip"); err != nil || same.Package.Name != "" {
		t.Fatal("offered current version")
	}
	var n int64
	if b, err := downloadRelease(ctx, client, o, func(received int64) { n = received }); err != nil || !bytes.Equal(b, data) || n != int64(len(data)) {
		t.Fatal(n, err)
	}
	for _, bad := range []string{"zip-datx", "z", "zip-data+"} {
		data = []byte(bad)
		if _, err := downloadRelease(ctx, client, o, nil); err == nil {
			t.Fatal("accepted corrupt package")
		}
	}
	data = []byte("zip-data")
	sum = append(sum, sum...)
	o.Sums = asset("SHA256SUMS.txt", sum)
	if _, err := downloadRelease(ctx, client, o, nil); err == nil {
		t.Fatal("accepted duplicate checksum")
	}
	release.Pre = true
	if _, err := checkRelease(ctx, client, "5.1.0", "zip"); err == nil {
		t.Fatal("accepted pre-release")
	}
	release.Pre = false
	release.Assets = append(release.Assets, release.Assets[0])
	if _, err := checkRelease(ctx, client, "5.1.0", "zip"); err == nil {
		t.Fatal("accepted duplicate file")
	}
}

func TestUpdateBridgeAndCancellation(t *testing.T) {
	token := strings.Repeat("b", 64)
	for _, action := range []string{"checkUpdate", "updateStatus", "cancelUpdate", "installUpdate", "downloadUpdate", "openReleases", "openAuthor", "openRepository"} {
		r := desktopRequest{Action: action, ID: "id", Token: token}
		raw, _ := json.Marshal(r)
		if _, err := decodeDesktopRequest(string(raw), token); err != nil {
			t.Fatal(err)
		}
		r.DeviceID = "unexpected"
		raw, _ = json.Marshal(r)
		if _, err := decodeDesktopRequest(string(raw), token); err == nil {
			t.Fatal("accepted extra parameter")
		}
	}
	w := &desktopWindow{}
	if _, err := w.updateCommand("installUpdate"); err == nil {
		t.Fatal("install before verification")
	}
	if _, err := w.updateCommand("downloadUpdate"); err == nil {
		t.Fatal("download before check")
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.updates.cancel = cancel
	w.updates.state.Stage = "downloading"
	if _, err := w.updateCommand("checkUpdate"); err == nil {
		t.Fatal("duplicate job")
	}
	if _, err := w.updateCommand("cancelUpdate"); err != nil || ctx.Err() == nil {
		t.Fatal("cancel failed")
	}
	w.updates.download(ctx, updateOffer{})
	if w.updates.state.Stage != "available" || w.updates.payload != nil {
		t.Fatal("cancel did not reset")
	}
}

func TestPortableUpdateRollback(t *testing.T) {
	archive := func(entry string) []byte {
		var buf bytes.Buffer
		out := zip.NewWriter(&buf)
		for _, name := range []string{entry, "GUI_USAGE.txt", "THIRD_PARTY_NOTICES.txt"} {
			f, _ := out.Create("GearPilot-6.0.0/" + name)
			f.Write([]byte("MZ" + name))
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	if _, err := portableContents(archive("../GearPilot.exe"), "6.0.0"); err == nil {
		t.Fatal("accepted path traversal")
	}
	files, err := portableContents(archive("GearPilot.exe"), "6.0.0")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "GearPilot.exe")
	original := map[string]string{"GearPilot.exe": "old", "other": "untouched", "GUI_USAGE.txt": "Mouse Control old"}
	for name, b := range original {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0600); err != nil {
			t.Fatal(err)
		}
	}
	failed := errors.New("simulated launch failure")
	if err := replacePortable(exe, files, func(path string) error { return failed }); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	for name, b := range original {
		if content, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(content) != b {
			t.Fatal(name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "THIRD_PARTY_NOTICES.txt")); !os.IsNotExist(err) {
		t.Fatal("incomplete rollback")
	}
	if err := replacePortable(exe, files, func(path string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if content, err := os.ReadFile(filepath.Join(dir, name)); err != nil || !bytes.Equal(b, content) {
			t.Fatal(name, err)
		}
	}
}

func TestGearPilotPackageNames(t *testing.T) {
	if releaseProduct("5.2.1") != "MouseControl" || releaseProduct("6.0.0") != "GearPilot" || releaseProduct("6.1.0") != "GearPilot" {
		t.Fatal("wrong release family")
	}
	zipFor := func(product, exe string) []byte {
		var buf bytes.Buffer
		out := zip.NewWriter(&buf)
		for _, name := range []string{exe, "GUI_USAGE.txt", "THIRD_PARTY_NOTICES.txt"} {
			f, err := out.Create(product + "-5.2.1/" + name)
			if err != nil {
				t.Fatal(err)
			}
			f.Write([]byte("MZ" + name))
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	old, err := portableContents(zipFor("MouseControl", "MouseControl.exe"), "5.2.1")
	if err != nil || string(old["GearPilot.exe"]) != "MZMouseControl.exe" {
		t.Fatal("legacy archive", err)
	}
	if _, err = portableContents(zipFor("MouseControl", "GearPilot.exe"), "5.2.1"); err == nil {
		t.Fatal("mixed executable names")
	}
	if _, err = portableContents(zipFor("GearPilot", "GearPilot.exe"), "5.2.1"); err == nil {
		t.Fatal("invalid directory")
	}
}

func TestPortablePreservesOtherApplicationsHelp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GUI_USAGE.txt")
	if err := os.WriteFile(path, []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"GearPilot.exe": []byte("MZ"), "GUI_USAGE.txt": []byte("new"), "THIRD_PARTY_NOTICES.txt": []byte("notice")}
	if err := replacePortable(filepath.Join(dir, "GearPilot.exe"), files, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "unrelated" {
		t.Fatal("overwrote unrelated file")
	}
}
func TestPublishedReleaseReadOnly(t *testing.T) {
	if os.Getenv("MOUSE_RELEASE_TEST") != "1" {
		t.Skip("network test")
	}
	ctx := context.Background()
	for _, format := range []string{"zip", "msi"} {
		o, err := checkRelease(ctx, updateClient(), "4.0.0", format)
		if err != nil {
			t.Fatal(err)
		}
		data, err := downloadRelease(ctx, updateClient(), o, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(o.Package.Name, len(data), checksum(data))
		if format == "zip" {
			if _, err := portableContents(data, o.Version); err != nil {
				t.Fatal(err)
			}
		}
	}
}
