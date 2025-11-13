package main

import (
	"fmt"
	"tilioschulze/extsort/internal/sorting"
)

func main() {
	data := []int32{80,23,1, -100, 3, 1000, -1000}
	sorting.MergeSort(data)
	fmt.Println(data)
}