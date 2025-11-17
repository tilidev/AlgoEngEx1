package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"time"
)

// was in early version. Currently not needed. Important stuff is in testcase and experiment folders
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

	ints := make([]int, num)
	_, count := randomwriter.ReadIntsFromFile(ints, "data/random_integers", 0)
	if count != num {fmt.Println("Read ints not same number as file!!!!")}
	fmt.Println(ints)
}
