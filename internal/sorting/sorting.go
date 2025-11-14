package sorting


func MergeSort(sequence []int32) {
	n := len(sequence)
	tmp := make([]int32, n)

	for blockWidth := 1; blockWidth < n; blockWidth *= 2 {
		mergeWidth := 2 * blockWidth

		for leftStart := 0; leftStart < n - 1; leftStart += mergeWidth {
			
			rightStart := leftStart + blockWidth
			rightOuter := min(leftStart + mergeWidth, n)
			merge(sequence, leftStart, rightStart, rightOuter, tmp)
			// fmt.Println(tmp, "left, right, last:", leftStart, rightStart, last)
		}
		// fmt.Println("merged width", mergeWidth)
		// fmt.Println("current sequence:", sequence)
	}
}

func merge(seq []int32, startLeft int, startRight int, rightOuter int, tmp []int32) {
	l, r, k := startLeft, startRight, 0
	// fmt.Println(l, r, last)
	// fmt.Println(seq[l], seq[r], seq[last])
	for l < startRight && r < rightOuter { // loop doesn't run if computed right-start is bigger than endpoint
		if seq[l] <= seq[r] {
			tmp[k] = seq[l]
			l++
		} else {
			tmp[k] = seq[r]
			r++
		}
		k++
	}

	if l != startRight {
		// fill up the rest of tmp with rest of lhs
		rest := copy(tmp[k:], seq[l:min(startRight, rightOuter)])
		k += rest
	}
	// l == startRight implies max(lhs) <= min(rhs)

	// fill seq with tmp upto k, rest of seq is correctly ordered 
	copy(seq[startLeft:(startLeft + k)], tmp[:k])
}