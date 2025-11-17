package main

import (
	"fmt"
	"slices"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"tilioschulze/extsort/internal/sorting"
	"time"
)

const ARTIFICIALMEM = 2048<<20 //2048 MiB

func main() {
	experimentSizes := []int{ARTIFICIALMEM/10, ARTIFICIALMEM/2, ARTIFICIALMEM, ARTIFICIALMEM*10}

	for _, experimentByteSize := range experimentSizes {
		numInts := experimentByteSize / 8 //to get 64bit integers

		fmt.Println("Writing", numInts, "integers to file. This roughly corresponds to", numInts*8/1024/1024, "MiB")
		randomwriter.WriteRandomFile(42, numInts, "data/random_integers")

		if experimentByteSize < ARTIFICIALMEM { // run in-memory sorting
			fmt.Println("Executing in-memory merge sort with", numInts, "integers")
			data := make([]int, numInts)
			randomwriter.ReadIntsFromFile(data, "data/random_integers", 0)
			start := time.Now()
			sorting.MergeSort(data)
			elapsed := time.Since(start)
			fmt.Println("Elapsed time:", elapsed)

			//verify
			sorted := slices.IsSorted(data)
			if sorted {
				fmt.Println("VERIFICATION: slice is correctly sorted with merge Sort")
				fmt.Println("")
			} else {
				panic("Slice incorrectly sorted")
			}

		}
		fmt.Println("--- External Memory Sorting ---")
		sorting.ExternalSort(ARTIFICIALMEM/3, "data/random_integers", ARTIFICIALMEM)
		
		fmt.Println("")
		fmt.Println("------------------")
		fmt.Println("")
	}
}