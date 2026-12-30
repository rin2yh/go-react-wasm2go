package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// packages は、変換するReact。ハッシュはnpmが公開しているもの。
var packages = []struct{ name, version, sha512 string }{
	{"react", "19.3.1", "QNhWdt7nrgVWWQG58QuGsAR3jv3Hbe4mb4vz7w2csnHavciZJgda1CPNaldF6eVxv90ud3jUXpKlHL69gO38yw=="},
	{"react-dom", "19.3.1", "Y0bARz53lhEC1NMCASs0/j+faB/zqt3R8hpvg1e8+61ZVJ4UL0UdC4cBbXfZMcIuhrfgeILTLe+ZeBCavQPtKQ=="},
	{"scheduler", "0.28.0", "juorfCmIkIw8tT+p5BXSm6PJjQF/ycEYmKyzURCIt/RaZIhL+PulbQ9Yu2z1HdOJDdqDTlxA1+xKBmHXJsczAw=="},
}

// react は、npmにある公式の配布物から、Reactを取り出す。
func react(args []string) error {
	for _, p := range packages {
		data, err := get(fmt.Sprintf("https://registry.npmjs.org/%s/-/%[1]s-%s.tgz", p.name, p.version))
		if err != nil {
			return err
		}
		if sum := sha512.Sum512(data); base64.StdEncoding.EncodeToString(sum[:]) != p.sha512 {
			return fmt.Errorf("%s %s の中身が、決めてあるハッシュと違います", p.name, p.version)
		}
		if err := untar(data, filepath.Join(args[0], p.name)); err != nil {
			return err
		}
	}
	return nil
}

// untar は、package/ の下をdirに取り出す。
func untar(data []byte, dir string) error {
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	for r := tar.NewReader(z); ; {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name := strings.TrimPrefix(h.Name, "package/")
		if !filepath.IsLocal(name) {
			return fmt.Errorf("取り出せない名前です: %s", h.Name)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
}
