package main

import (
	"fmt"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"tilioschulze/extsort/internal/sorting"
	"time"
)

func test(data []int32) {
	// fmt.Println(data)
	start:=time.Now()
	sorting.MergeSort(data)
	// slices.Sort(data)
	// fmt.Println(data)
	fmt.Println("time: ", time.Since(start))
}

func testGen(seed int, l int) []int32 {
	data := randomwriter.RandomNumbers(seed, l, 1000000)
	return data
}

func main() {
	test(testGen(123, 20000000))
	test(testGen(13, 20000000))
	test(testGen(23, 20000000))
}