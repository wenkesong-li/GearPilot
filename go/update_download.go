//go:build gui && windows

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	authorURL     = "https://github.com/wenkesong-li"
	repositoryURL = authorURL + "/GearPilot"
	releasesURL   = repositoryURL + "/releases"
	latestURL     = "https://api.github.com/repos/wenkesong-li/GearPilot/releases/latest"
	maxUpdateSize = 64 << 20
)

type releaseAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type githubRelease struct {
	Tag    string         `json:"tag_name"`
	Notes  string         `json:"body"`
	Draft  bool           `json:"draft"`
	Pre    bool           `json:"prerelease"`
	Assets []releaseAsset `json:"assets"`
}
type updateOffer struct {
	Version, Notes string
	Package, Sums  releaseAsset
}

// 发布流水线只为 v主.次.修订 生成正式版。不要用字符串比较 5.10 和 5.9。
func stableVersion(v string) ([3]int, bool) {
	var result [3]int
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return result, false
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil || strconv.Itoa(int(n)) != part {
			return result, false
		}
		result[i] = int(n)
	}
	return result, true
}
func compareVersion(latest, current string) (bool, error) {
	a, ok := stableVersion(latest)
	b, valid := stableVersion(current)
	if !ok || !valid {
		return false, errors.New("版本号不符合正式版格式")
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}

func allowReleaseRedirect(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}

func updateClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 || !allowReleaseRedirect(req.URL) || via[0].URL.Host != "github.com" {
			return errors.New("下载来源不匹配")
		}
		return nil
	}}
}

func getUpdate(ctx context.Context, client *http.Client, endpoint string, limit int64, progress func(int64)) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("更新地址无效")
	}
	req.Header.Set("User-Agent", "GearPilot/"+version)
	if endpoint == latestURL {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("无法连接 GitHub，请检查网络后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 403 || resp.StatusCode == 429 {
		return nil, errors.New("GitHub 暂时限制了请求，请稍后再试")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub 返回 HTTP %d，请稍后再试", resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return nil, errors.New("更新文件超过预期大小")
	}
	var out bytes.Buffer
	b := make([]byte, 64<<10)
	for {
		n, err := resp.Body.Read(b)
		if int64(out.Len()+n) > limit {
			return nil, errors.New("更新文件超过预期大小")
		}
		out.Write(b[:n])
		if progress != nil && n > 0 {
			progress(int64(out.Len()))
		}
		if err == io.EOF {
			return out.Bytes(), nil
		}
		if err != nil {
			return nil, errors.New("下载被中断，请重新下载")
		}
	}
}

func findAsset(assets []releaseAsset, name string, maxSize int64) (releaseAsset, error) {
	var result releaseAsset
	for _, a := range assets {
		if a.Name != name {
			continue
		}
		hash, ok := strings.CutPrefix(a.Digest, "sha256:")
		raw, err := hex.DecodeString(hash)
		if !ok || err != nil || len(raw) != sha256.Size || result.Name != "" || a.Size <= 0 || a.Size > maxSize {
			return result, errors.New("发布文件大小或 SHA-256 信息异常")
		}
		result = a
	}
	if result.Name == "" {
		return result, errors.New("正式版缺少所需的安装包或校验文件")
	}
	return result, nil
}

// 已发布的旧包不能重命名。根据版本确定唯一合法的包名，不接受任意发布附件。
func releaseProduct(v string) string {
	if newer, err := compareVersion("6.0.0", v); err == nil && newer {
		return "MouseControl"
	}
	return "GearPilot"
}

func checkRelease(ctx context.Context, client *http.Client, current, format string) (updateOffer, error) {
	var o updateOffer
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	data, err := getUpdate(ctx, client, latestURL, 1<<20, nil)
	if err != nil {
		return o, err
	}
	var release githubRelease
	if json.Unmarshal(data, &release) != nil || release.Draft || release.Pre || !strings.HasPrefix(release.Tag, "v") {
		return o, errors.New("没有找到有效的 GitHub 正式版")
	}
	o.Version = strings.TrimPrefix(release.Tag, "v")
	newer, err := compareVersion(o.Version, current)
	if err != nil || !newer {
		return o, err
	}
	o.Notes = strings.TrimSpace(release.Notes)
	if format != "msi" && format != "zip" {
		return o, errors.New("无法识别安装方式")
	}
	o.Package, err = findAsset(release.Assets, releaseProduct(o.Version)+"-"+o.Version+"-windows-x64."+format, maxUpdateSize)
	if err != nil {
		return o, err
	}
	o.Sums, err = findAsset(release.Assets, "SHA256SUMS.txt", 64<<10)
	return o, err
}

func checksum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func downloadRelease(ctx context.Context, client *http.Client, o updateOffer, progress func(int64)) ([]byte, error) {
	// 所有路径由合法的版本号和固定文件名组成，不接受发布说明或网页传入的 URL。
	fetch := func(asset releaseAsset, report func(int64)) ([]byte, error) {
		data, err := getUpdate(ctx, client, releasesURL+"/download/v"+o.Version+"/"+asset.Name, asset.Size, report)
		if err != nil {
			return nil, err
		}
		if int64(len(data)) != asset.Size || "sha256:"+checksum(data) != asset.Digest {
			return nil, errors.New("GitHub 文件完整性校验失败，请重新下载")
		}
		return data, nil
	}
	sums, err := fetch(o.Sums, nil)
	if err != nil {
		return nil, err
	}
	matches := 0
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == o.Package.Name {
			if "sha256:"+fields[0] != o.Package.Digest {
				return nil, errors.New("安装包与 SHA-256 清单不一致")
			}
			matches++
		}
	}
	if matches != 1 {
		return nil, errors.New("清单中缺少唯一的安装包校验值")
	}
	return fetch(o.Package, progress)
}
