package main

import (
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	commands := map[string]func(args []string) error{"patch": patch, "overlay": overlay, "zig": fetchZig}
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		log.Fatal("Usage:\n  porffor patch new-c previous-c\n  porffor overlay generated-go engine\n  porffor zig directory")
	}
	if err := commands[os.Args[1]](os.Args[2:]); err != nil {
		log.Fatal(err)
	}
}
