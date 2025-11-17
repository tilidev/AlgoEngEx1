package main

import (
	"fmt"
	"slices"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"tilioschulze/extsort/internal/sorting"
	"time"
)

// test with 10 mib available memory and 100 mib data
func testcaseExtSort() {
	lenData := (100<<20) / 8
	fmt.Println("Writing", lenData, "integers to file. Corresponds to", lenData*8/1024/1024, "MiB")
	randomwriter.WriteRandomFile(420, lenData, "data/random_integers")
	sorting.ExternalSort((10<<20)/3, "data/random_integers", 10<<20)
}

func testcaseMergeSort() {
	lenData := (100<<20) / 8
	data := randomwriter.RandomNumbers(911, lenData)
	fmt.Println("In-Memory Merge Sort:")
	start := time.Now()
	sorting.MergeSort(data)
	fmt.Println("Elapsed time:", time.Since(start))
	//verify
	sorted := slices.IsSorted(data)
	if sorted {
		fmt.Println("VERIFICATION: slice is correctly sorted with merge Sort")
		fmt.Println("")
	} else {
		panic("Slice incorrectly sorted")
	}
}

func main() {
	testcaseExtSort()
	sorting.VerifyFileSorted("data/random_integers")
	fmt.Println("-----------")
	testcaseMergeSort()
}