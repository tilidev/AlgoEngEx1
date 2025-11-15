package main

import (
	"log"
	"os"
	"strconv"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"time"
)

func main() {
	seed, err := strconv.Atoi(os.Args[1])
	if err != nil {
		panic(err)
	}
	num, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	start := time.Now()
	randomwriter.WriteRandomFile(seed, num, "test")
	elapsed := time.Since(start)
	log.Printf("File creation took %s", elapsed)
}
