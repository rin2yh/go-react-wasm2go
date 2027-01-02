package app

import (
	"reflect"
	"testing"
)

func Test_groupFiles(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  []node
	}{
		{"no file", nil, nil},
		{"files in order", []string{"main.go", "go.mod"}, []node{{name: "go.mod", path: "go.mod"}, {name: "main.go", path: "main.go"}}},
		{"directories come first", []string{"main.go", "app/app.go"}, []node{{"app", "app/", []node{{name: "app.go", path: "app/app.go"}}}, {name: "main.go", path: "main.go"}}},
		{"nested directories", []string{"a/b/c.go", "a/d.go"}, []node{{"a", "a/", []node{{"b", "a/b/", []node{{name: "c.go", path: "a/b/c.go"}}}, {name: "d.go", path: "a/d.go"}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := groupFiles("", tt.names); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("groupFiles(%q) = %+v, want %+v", tt.names, got, tt.want)
			}
		})
	}
}
