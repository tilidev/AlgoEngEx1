package main

import (
	"fmt"
	"slices"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"tilioschulze/extsort/internal/sorting"
	"time"
)

func test(data []int) {
	// fmt.Println(data)
	start:=time.Now()
	newSlice := make([]int, len(data))
	copy(newSlice, data)
	sorting.MergeSort(data)
	slices.Sort(newSlice)
	if slices.Equal(data, newSlice) {
		fmt.Println("Same Slice!!!!!")
	} else {
		fmt.Println("You fucked up")
	}
	// fmt.Println(data)
	fmt.Println("time: ", time.Since(start))
}

func testGen(seed int, l int) []int {
	data := randomwriter.RandomNumbers(seed, l, 1000000)
	return data
}

func main() {
	test(testGen(123, 2000))
	test(testGen(13, 2048))
	test(testGen(3, 17))
	test(testGen(1, 29))
	test(testGen(5, 1))
	test(testGen(2300, 7))
	test(testGen(2300, 0))
}