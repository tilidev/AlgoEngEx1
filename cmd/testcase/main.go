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

func testExtSort() {
	// test with 1 mb available memory
	lenData := 1<<28 //twice as many ints as memory
	randomwriter.WriteRandomFile(420, lenData, "data/random_integers")
	data_in := make([]int, lenData)
	randomwriter.ReadIntsFromFile(data_in, "data/random_integers", 0)
	sorting.ExternalSort((1<<30)/3, "data/random_integers", 1<<30)
}

func main() {
	// test(testGen(123, 2000))
	// test(testGen(13, 2048))
	// test(testGen(3, 17))
	// test(testGen(1, 29))
	// test(testGen(5, 1))
	// test(testGen(2300, 7))
	// test(testGen(2300, 0))
	testExtSort()
	sorting.VerifyFileSorted("data/random_integers")
}