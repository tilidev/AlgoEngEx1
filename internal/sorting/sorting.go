package sorting

import "fmt"


func MergeSort(sequence []int32) {
	seqLength := len(sequence)
	uneven := seqLength % 2

	for blockWidth := 1; blockWidth <= seqLength/2; blockWidth *= 2 {
		mergeWidth := 2 * blockWidth
		// make tmp only as long as needed, but allow for longer last subsequence, see merge() 
		tmp := make([]int32, mergeWidth, mergeWidth + uneven)

		for mergeOp := 0; mergeOp < seqLength/mergeWidth; mergeOp++ {
			if uneven == 1 && mergeOp == seqLength/mergeWidth - 1 {
				tmp = append(tmp, 0)
			}
			
			leftIdx := mergeOp * mergeWidth
			rightIdx := leftIdx + blockWidth
			
			merge(sequence, leftIdx, rightIdx, tmp)
			fmt.Println(tmp)
		}
		fmt.Println("merged width", mergeWidth)
		fmt.Println("current sequence:", sequence)
	}
}

func merge(seq []int32, leftIdx int, rightIdx int, tmp []int32) {
	// premise: seq is sorted in blocks leftIdx:rightIdx and rightIdx:(rightIdx+(rightIdx-leftIdx [+1]))
	// left block is never longer than right block
	// tmp should encode the actual amount of place if uneven rhs
	// this function operates on the passed sequence and changes the order of the values 
	// to sort them between leftIdx:(leftIdx+len(tmp))
	uneven := len(tmp) % 2

	baseWidth := rightIdx - leftIdx
	l, r, k := 0, 0, 0
	for l < baseWidth && r < baseWidth + uneven {
		if seq[leftIdx + l] <= seq[rightIdx + r] {
			tmp[k] = seq[leftIdx + l]
			l++
		} else {
			tmp[k] = seq[rightIdx + r]
			r++
		}
		k++
	}

	if l != baseWidth {
		// fill up the rest of tmp with rest of lhs
		rest := copy(tmp[k:], seq[(leftIdx + l):rightIdx])
		k += rest
	}
	// No need to check l==baseWidth => Everything from rightIdx + r in seq is already correctly sorted as per the premise
	// and l == baseWidth implies max(lhs) <= min(rhs)

	// fill seq with tmp upto k
	copy(seq[leftIdx:(leftIdx + k)], tmp)
}