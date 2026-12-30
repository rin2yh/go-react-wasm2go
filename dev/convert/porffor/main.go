// porffor は、JSをGoにする途中で使う道具。c.sh などのスクリプト から呼ぶ。
//
//	porffor patch 新しいC 前のC      Porfforが作ったCを書き換え、変わったファイルだけを前のものと入れ替える
//	porffor overlay 作ったGo エンジン   go build -overlay に渡すJSONを出力する
//	porffor zig ディレクトリ           Cコンパイラ（zig）を取ってくる
//	porffor react ディレクトリ         変換するReactを取ってくる
package main

import (
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	commands := map[string]func(args []string) error{"patch": patch, "overlay": overlay, "zig": zig, "react": react}
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		log.Fatal("使い方は dev/convert/porffor/main.go にあります")
	}
	if err := commands[os.Args[1]](os.Args[2:]); err != nil {
		log.Fatal(err)
	}
}
