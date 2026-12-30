package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
)

// overlay は、engineの中身をbuiltのものに見せる。engineにだけあるファイルは、ないことにする。
func overlay(args []string) error {
	built, engine := args[0], args[1]
	replace := map[string]string{}
	add := func(root string, value func(path string) string) error {
		return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, path)
			replace[filepath.Join(engine, rel)] = value(path)
			return err
		})
	}
	if err := add(engine, func(string) string { return "" }); err != nil {
		return err
	}
	if err := add(built, func(path string) string { return path }); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"Replace": replace})
}
