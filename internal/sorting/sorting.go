package sorting

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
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


func ExternalSort(blockSizeBytes int64, inputPath string, availableMem int64) {
	// Phase 0: setup, sanity check, e.g. availableMem proportional to 3*blockSizeBytes
	dataTmp, err := os.CreateTemp("", "tmpInts")
	if err != nil {
		panic(err)
	}
	tempName := dataTmp.Name()
	defer os.Remove(tempName)
	defer dataTmp.Close()

	tmpInts := bufio.NewWriter(dataTmp)

	memSpaceInts64 := availableMem / 8
	runBufferLength := memSpaceInts64 / 2 // conservative memory usage
	blockLength := blockSizeBytes / 8
	if blockSizeBytes > availableMem / 3 {
		fmt.Println("Block size should be proportional to 1/3 of available memory")
		os.Exit(1)
	}
	
	// Phase 1: partitioning and sorting
	runBuffer := make([]int, runBufferLength)
	numRuns := 0

	offset := 0
	fileDone := false
	for !fileDone {
		// populate runBuffer with integers from file
		start := offset
		fileDone, offset = randomwriter.ReadIntsFromFile(runBuffer, inputPath, offset)
		numIntsRead := offset - start
		numRuns += 1

		// sort run using standard lib (pattern-defeating quicksort)
		slices.Sort(runBuffer[:numIntsRead])

		// write sorted run to tmpFile
		writeInts(runBuffer[:numIntsRead], tmpInts)
	}

	// Phase 2: 2-way-merging of tmp file to input file
	// outer outer loop: while numRuns > 0, merge runs
	// outer loop: begin with first two runs (0, 1) and iterate using nextRun = max(i, j) + 1 if depleted
	// inner loop: 	2-way merge, load block for each run, compare ascending and merge into outBuffer
	//				if block depleted, get next 
	for numRuns > 1 { // if 1, everything is sorted
		numRuns = mergeRuns(blockLength, numRuns, tempName, runBufferLength, inputPath)
	}
}

// merges all runs of #runBufferLength ints from file tempName
func mergeRuns(blockLength int64, numRuns int, tempName string, runBufferLength int64, writePath string) (remainingRuns int) {
	runIdxA, runIdxB := 0, 1
	blockA := make([]int, blockLength)
	blockB := make([]int, blockLength)
	mergeBlock := make([]int, blockLength)

	file, err := os.Create(writePath)
	if err != nil {
		panic(err)
	}
	oW := bufio.NewWriter(file)
	
	depletedA, depletedB := false, false
	// loop through runs
	a, b, mergeIdx := 0, 0, 0
	for runIdxA < numRuns && runIdxB < numRuns { // should be same as checking if file is depleted CHANGE CONDITION
	// for !(depletedA || depletedB) {	
		// LOAD FIRST BLOCK from runs A and B
		endRunA := (runIdxA+1)*int(runBufferLength)
		endRunB := (runIdxB+1)*int(runBufferLength)

		offsetBlockA := runIdxA * int(blockLength)
		offsetBlockB := runIdxB * int(blockLength)
		depletedA, offsetBlockA = randomwriter.ReadIntsFromFile(blockA, tempName, offsetBlockA)
		depletedB, offsetBlockB = randomwriter.ReadIntsFromFile(blockB, tempName, offsetBlockB)
		boundBlockA := min(offsetBlockA, (runIdxA+1)*int(runBufferLength)) //file depleted => offset, short block: (idx+1)*length
		boundBlockB := min(offsetBlockB, (runIdxB+1)*int(runBufferLength))

		// actual merging logic here:
		// TODO inner loop
		for {
			if blockA[a] <= blockB[b] {
				mergeBlock[mergeIdx] = blockA[a]
				a++
				mergeIdx++
			} else {
				mergeBlock[mergeIdx] = blockB[b]
				b++
				mergeIdx++
			}
			// check & reset indices, load blocks, write mergeBlock and reset mergeIdx
			if mergeIdx == int(runBufferLength) {
				// write mergeBlock to file and reset merge blcok index
				writeInts(mergeBlock, oW)
				mergeIdx = 0
			}
			if a == endRunA {
				runIdxA += 2
			}
			if a == boundBlockA {
				// load next block
				a = 0				
			}
			if b == endRunB {
				runIdxB += 2
			}
			if b == boundBlockB {
				b = 0
			}
		}

	}

	if depletedA {
		// handle filling with rest of blockB
	}
	if depletedB {
		// handle filling with rest of blockA
	}
	return remainingRuns
}


func writeInts(fromSlice []int, outWriter *bufio.Writer) {
	byteIntBuf := make([]byte, 8)
	for _, v := range fromSlice {
		binary.LittleEndian.PutUint64(byteIntBuf, uint64(v))
		if _, err := outWriter.Write(byteIntBuf); err != nil {
			panic(err)
		}
	}
	outWriter.Flush()
}