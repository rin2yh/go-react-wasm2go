package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const zigVersion = "0.17.1"

// fetchZig は、PyPIにある公式の配布物から、この環境のものを取り出す。中身はziglang.orgのものと同じで、Pythonは使わない。
func fetchZig(args []string) error {
	platform := map[string]string{
		"linux/amd64":   "manylinux_2_12_x86_64",
		"linux/arm64":   "manylinux_2_17_aarch64",
		"darwin/amd64":  "macosx_13_0_x86_64",
		"darwin/arm64":  "macosx_13_0_arm64",
		"windows/amd64": "win_amd64",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	if platform == "" {
		return fmt.Errorf("%s/%s 用のzigがありません", runtime.GOOS, runtime.GOARCH)
	}
	info, err := download("https://pypi.org/pypi/ziglang/" + zigVersion + "/json")
	if err != nil {
		return err
	}
	var release struct {
		URLs []struct {
			Filename, URL string
			Digests       struct{ SHA256 string }
		}
	}
	if err := json.Unmarshal(info, &release); err != nil {
		return err
	}
	for _, f := range release.URLs {
		if !strings.Contains(f.Filename, "-"+platform) {
			continue
		}
		data, err := download(f.URL)
		if err != nil {
			return err
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.Digests.SHA256 {
			return fmt.Errorf("%s の中身が、公開されているハッシュと違います", f.Filename)
		}
		return unzip(data, args[0])
	}
	return fmt.Errorf("zig %s に %s 用のものがありません", zigVersion, platform)
}

func download(url string) ([]byte, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return io.ReadAll(res.Body)
}

// unzip は、ziglang/ の下をdirに取り出す。
func unzip(data []byte, dir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range r.File {
		name, ok := strings.CutPrefix(f.Name, "ziglang/")
		if !ok || strings.HasSuffix(name, "/") {
			continue
		}
		if !filepath.IsLocal(name) {
			return fmt.Errorf("取り出せない名前です: %s", f.Name)
		}
		if err := extract(f, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func extract(f *zip.File, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	from, err := f.Open()
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(to, from); err != nil {
		to.Close()
		return err
	}
	return to.Close()
}
