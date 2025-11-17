package main

import (
	"fmt"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"tilioschulze/extsort/internal/sorting"
)

// test with 10 mib available memory and 100 mib data
func testcaseExtSort() {
	lenData := 400<<20 / 8
	fmt.Println("Writing", lenData, "integers to file. Corresponds to", lenData*8/1024/1024, "MiB")
	randomwriter.WriteRandomFile(420, lenData, "data/random_integers")
	sorting.ExternalSort((40<<20)/3, "data/random_integers", 40<<20)
}

func main() {
	testcaseExtSort()
	sorting.VerifyFileSorted("data/random_integers")
}