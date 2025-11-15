package sorting

import (
	"bufio"
	"encoding/binary"
	"slices"
	randomwriter "tilioschulze/extsort/internal/random_writer"
)


func MergeSort(sequence []int) {
	n := len(sequence)
	tmp := make([]int, n)

	for blockWidth := 1; blockWidth < n; blockWidth *= 2 {
		mergeWidth := 2 * blockWidth

		for leftStart := 0; leftStart < n - 1; leftStart += mergeWidth {
			
			rightStart := leftStart + blockWidth
			rightOuter := min(leftStart + mergeWidth, n)
			merge(sequence, leftStart, rightStart, rightOuter, tmp)
		}
	}
}


func merge(seq []int, startLeft int, startRight int, rightOuter int, tmp []int) {
	l, r, k := startLeft, startRight, 0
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


func ExternalSort(dataIn bufio.Reader, dataTmp bufio.Writer, blockSizeBytes int64, inputPath string, availableMem int64) {
	// Phase 0: sanity check, e.g. availableMem proportional to 3*blockSizeBytes
	//TODO proportional blocksize to availableMem/3
	memSpaceInts64 := availableMem / 8
	
	// Phase 1: partitioning and sorting
	runBuffer := make([]int, memSpaceInts64/2)
	numRuns := 0

	offset := 0
	for offset > -1 { // -1 if io.EOF of input file is reached
		// populate runBuffer with integers from file
		start := offset
		offset = randomwriter.ReadIntsFromFile(runBuffer, inputPath, offset)
		numIntsRead := offset - start
		numRuns += 1

		// sort run using standard lib (pattern-defeating quicksort)
		slices.Sort(runBuffer[:numIntsRead])

		// write sorted run to tmpFile
		byteIntBuf := make([]byte, 8)
		for _, v := range runBuffer[:numIntsRead] {
			binary.LittleEndian.PutUint64(byteIntBuf, uint64(v))
			if _, err := dataTmp.Write(byteIntBuf); err != nil {panic(err)}
		}
		dataTmp.Flush()
	}

	// Phase 2: 2-way-merging of tmp file to input file
	// TODO
}