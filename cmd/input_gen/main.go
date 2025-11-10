package main

import (
	"os"
	"strconv"
	randomwriter "tilioschulze/extsort/internal/random_writer"
)

func main() {
	seed, err := strconv.Atoi(os.Args[1])
	if err != nil {
		println(err)
		os.Exit(1)
	}
	num, err := strconv.Atoi(os.Args[2])
	if err != nil {
		println(err)
		os.Exit(1)
	}
	randomwriter.WriteFile(seed, num, "test")
}
