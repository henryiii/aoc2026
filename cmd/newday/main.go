package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: newday DAY")
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 {
		log.Fatal("DAY must be a positive integer")
	}

	dir := fmt.Sprintf("cmd/day%02d", day)
	if err := os.Mkdir(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS("cmd/newday/_template")); err != nil {
		log.Fatal(err)
	}
	fmt.Println(dir)
}
