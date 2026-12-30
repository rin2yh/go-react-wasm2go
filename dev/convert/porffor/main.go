package main

import (
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	commands := map[string]func(args []string) error{"patch": patch, "overlay": overlay, "zig": fetchZig}
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		log.Fatal("使い方:\n  porffor patch 新しいC 前のC\n  porffor overlay 作ったGo エンジン\n  porffor zig ディレクトリ")
	}
	if err := commands[os.Args[1]](os.Args[2:]); err != nil {
		log.Fatal(err)
	}
}
