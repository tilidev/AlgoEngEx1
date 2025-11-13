package sorting


func MergeSort(sequence []int32) {

}

func Merge(seq []int32, leftIdx int, rightIdx int, tmp []int32) {
	// premise: seq is sorted in blocks leftIdx:rightIdx and rightIdx:(rightIdx+(rightIdx-leftIdx [+1]))
	// left block is never longer than right block
	// tmp should encode the actual amount of place if uneven rhs
	// this function operates on the passed sequence and changes the order of the values 
	// to sort them between leftIdx:(leftIdx+len(tmp))
	rTail := len(tmp) % 2

	baseWidth := rightIdx - leftIdx
	l, r, k := 0, 0, 0
	for l < baseWidth && r < baseWidth + rTail {
		if seq[leftIdx + l] <= seq[rightIdx + r] {
			tmp[k] = seq[leftIdx + l]
			l++
		} else {
			tmp[k] = seq[rightIdx + r]
			r++
		}
		k++
	}
	println("done")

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