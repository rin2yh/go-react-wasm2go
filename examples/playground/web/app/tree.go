package app

import (
	"slices"
	"strings"
)

type node struct {
	name, path string
	children   []node
}

func groupFiles(prefix string, names []string) []node {
	var dirs, files []node
	within := map[string][]string{}
	for _, name := range slices.Sorted(slices.Values(names)) {
		dir, rest, nested := strings.Cut(name, "/")
		if !nested {
			files = append(files, node{name: name, path: prefix + name})
			continue
		}
		if _, seen := within[dir]; !seen {
			dirs = append(dirs, node{name: dir, path: prefix + dir + "/"})
		}
		within[dir] = append(within[dir], rest)
	}
	for i, d := range dirs {
		dirs[i].children = groupFiles(d.path, within[d.name])
	}
	return append(dirs, files...)
}
