package sorting

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
	randomwriter "tilioschulze/extsort/internal/random_writer"
	"time"
)

// helper for durations
func SumDurations(durations []time.Duration) time.Duration {
    var total time.Duration
    for _, d := range durations {
        total += d
    }
    return total
}

// --- in-memory iterative merge sort ---

func MergeSort(sequence []int) {
	n := len(sequence)
	tmp := make([]int, n)

	for blockWidth := 1; blockWidth < n; blockWidth *= 2 {
		mergeWidth := 2 * blockWidth

		for leftStart := 0; leftStart < n-1; leftStart += mergeWidth {
			rightStart := leftStart + blockWidth
			rightOuter := min(leftStart+mergeWidth, n)
			merge(sequence, leftStart, rightStart, rightOuter, tmp)
		}
	}
}

func merge(seq []int, startLeft int, startRight int, rightOuter int, tmp []int) {
	l, r, k := startLeft, startRight, 0
	for l < startRight && r < rightOuter {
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
		rest := copy(tmp[k:], seq[l:min(startRight, rightOuter)])
		k += rest
	}

	copy(seq[startLeft:(startLeft+k)], tmp[:k])
}

// ---- external sort ----

func ExternalSort(blockSizeBytes int64, inputPath string, availableMem int64) {
	// Phase 0: setup and sanity checks
	dataTmp, err := os.CreateTemp("", "tmpInts")
	if err != nil {
		panic(err)
	}
	tempName := dataTmp.Name()
	defer os.Remove(tempName)
	// not needed after phase 1
	defer dataTmp.Close()

	tmpInts := bufio.NewWriter(dataTmp)

	memSpaceInts64 := availableMem / 8
	runBufferLength := memSpaceInts64 // number of ints per initial run can be tuned
	blockLength := blockSizeBytes / 8 // ints per io block

	if blockSizeBytes > availableMem / 3 {
		fmt.Println("Block size should be max proportional to 1/3 available mem")
		os.Exit(1)
	}

	// Phase 1: partitioning input into sorted runs written to temp file
	fmt.Println("Starting external sort phase 1!")
	ioTimes, sortTimes := make([]time.Duration, 100), make([]time.Duration, 100)
	start := time.Now()

	runBuffer := make([]int, runBufferLength)
	numRuns := 0
	totalInts := 0

	offset := 0 // integer position in file (byte positions abstracted away)
	fileDone := false
	for !fileDone {
		start := offset
		
		t0 := time.Now()
		fileDone, offset = randomwriter.ReadIntsFromFile(runBuffer, inputPath, offset)
		dur := time.Since(t0)
		ioTimes = append(ioTimes, dur)

		if fileDone && offset == -1 { //if EOF & nothing was read
			break
		}
		numIntsRead := offset - start
		if numIntsRead == 0 {
			break
		}

		numRuns++
		totalInts += numIntsRead

		fmt.Println(
			"Phase 1: read", numIntsRead, "integers into runBuffer.",
			"Corresponds to", numIntsRead*8/1024/1024, "MiB",
			"| read time:", dur,
		)

		sortStart := time.Now()
		slices.Sort(runBuffer[:numIntsRead]) // run is sorted here with pdqsort
		afterSort := time.Now()
		sortTimes = append(sortTimes, afterSort.Sub(sortStart))

		t0 = time.Now() 
		writeInts(runBuffer[:numIntsRead], tmpInts) // write sorted run to tmp file
		dur = time.Since(t0)
		ioTimes = append(ioTimes, dur)

		writeTime := time.Since(afterSort)
		fmt.Println(
			"Phase 1: sorted and wrote integers to temporary file",
			"| sort time:", afterSort.Sub(sortStart),
			"write time:", writeTime,
		)
	}

	if err := tmpInts.Flush(); err != nil {
		panic(err)
	}
	if err := dataTmp.Sync(); err != nil {
		panic(err)
	}

	if numRuns == 0 {
		// nothing to sort
		return
	}

	// Phase 2: 2-way merging in multiple rounds
	fmt.Println("Starting Phase 2!")
	startPhase2 := time.Now()

	// switch between tempName and inputPath
	inFile := tempName
	outFile := inputPath

	// current run length in ints (doubles each pass)
	currentRunLen := int(runBufferLength)

	for numRuns > 1 {
		beforeMerge := time.Now()
		// entire pass for merging adjacent runs is done in mergeRuns()
		numRuns = mergeRuns(
			blockLength,
			numRuns,
			inFile,
			currentRunLen,
			outFile,
			totalInts,
		)
		mergeTime := time.Since(beforeMerge)
		fmt.Println("Phase 2: Merged runs in", mergeTime, "|", numRuns, "to merge in next round")
		currentRunLen *= 2
		inFile, outFile = outFile, inFile
	}

	fmt.Println("Done with merging!")
	fmt.Println("\nSUMMARY:")
	fmt.Println("BlockSize in MiB:", blockSizeBytes/1024/1024, "Memory in MiB:", availableMem/1024/1024)
	fmt.Println("Time elapsed phase 1:", startPhase2.Sub(start))
	fmt.Println("--- Time spent on IO:", SumDurations(ioTimes), "& on sorting:", SumDurations(sortTimes))
	fmt.Println("Time elapsed phase 2:", time.Since(startPhase2))
	fmt.Println("Total time elapsed for external sort:", time.Since(start))

	// After the loop, the final sorted data is in inFile.
	// If that's not inputPath, copy it back.
	if inFile != inputPath {
		if err := copyFile(inFile, inputPath); err != nil {
			panic(err)
		}
	}
}

// merges all runs (each of length up to runLen ints) from inPath into outPath
// using 2-way merging; returns new number of runs after this pass
func mergeRuns(blockLength int64, numRuns int, inPath string, runLen int, outPath string, totalInts int) (remainingRuns int) {
	blockLen := int(blockLength)
	if blockLen <= 0 {
		panic("blockLength must be > 0")
	}

	blockA := make([]int, blockLen)
	blockB := make([]int, blockLen)
	mergeBlock := make([]int, blockLen)

	outFile, err := os.Create(outPath)
	if err != nil {
		panic(err)
	}
	defer outFile.Close()

	oW := bufio.NewWriter(outFile)
	defer func() {
		if err := oW.Flush(); err != nil {
			panic(err)
		}
	}()

	remainingRuns = 0

	for runIdxA := 0; runIdxA < numRuns; runIdxA += 2 {
		runStartA := runIdxA * runLen
		runEndA := min(runStartA+runLen, totalInts)

		if runIdxA+1 >= numRuns {
			// odd last run => copy to input file
			copyRun(inPath, oW, runStartA, runEndA, blockA)
			remainingRuns++
			break
		}

		runStartB := (runIdxA + 1) * runLen
		runEndB := min(runStartB+runLen, totalInts)

		mergeTwoRuns(
			inPath, oW,
			blockA, blockB, mergeBlock,
			runStartA, runEndA,
			runStartB, runEndB,
			blockLen,
		)
		remainingRuns++
	}

	return remainingRuns
}

// mergeTwoRuns merges [runStartA, runEndA) and [runStartB, runEndB)
// (global integer indices) from inPath into outWriter using blocks.
func mergeTwoRuns(
	inPath string,
	outWriter *bufio.Writer,
	blockA, blockB, mergeBlock []int,
	runStartA, runEndA, runStartB, runEndB int, // these are global int indices (integer starting positions in file)
	blockLen int,
) {
	cursorA := runStartA
	cursorB := runStartB

	fillA, fillB := 0, 0 // amount of integers read to block
	iA, iB := 0, 0 // local block indices

	loadBlockA := func() {
		if cursorA >= runEndA {
			fillA = 0
			iA = 0
			return
		}
		maxToRead := min(blockLen, runEndA-cursorA)
		old := cursorA
		_, cursorA = randomwriter.ReadIntsFromFile(blockA[:maxToRead], inPath, cursorA)
		fillA = cursorA - old
		iA = 0
	}

	loadBlockB := func() {
		if cursorB >= runEndB {
			fillB = 0
			iB = 0
			return
		}
		maxToRead := min(blockLen, runEndB-cursorB)
		old := cursorB
		_, cursorB = randomwriter.ReadIntsFromFile(blockB[:maxToRead], inPath, cursorB)
		fillB = cursorB - old
		iB = 0
	}

	loadBlockA()
	loadBlockB()

	m := 0 // idx for mergeBlock

	flushMergeBlock := func() {
		if m == 0 {
			return
		}
		writeInts(mergeBlock[:m], outWriter)
		m = 0
	}

	// core merging logic
	for fillA > 0 || fillB > 0 {
		// choose source
		if fillA > 0 && fillB > 0 {
			if blockA[iA] <= blockB[iB] {
				mergeBlock[m] = blockA[iA]
				iA++
				if iA == fillA {
					loadBlockA()
				}
			} else {
				mergeBlock[m] = blockB[iB]
				iB++
				if iB == fillB {
					loadBlockB()
				}
			}
		} else if fillA > 0 {
			mergeBlock[m] = blockA[iA]
			iA++
			if iA == fillA {
				loadBlockA()
			}
		} else { // fillB > 0
			mergeBlock[m] = blockB[iB]
			iB++
			if iB == fillB {
				loadBlockB()
			}
		}

		m++
		if m == blockLen {
			flushMergeBlock()
		}
	}

	flushMergeBlock()
}

// copyRun copies [runStart, runEnd) (global integer indices) from inPath to outWriter using blockBuf.
func copyRun(inPath string, outWriter *bufio.Writer, runStart, runEnd int, blockBuf []int) {
	cursor := runStart
	remaining := runEnd - runStart
	blockLen := len(blockBuf)

	for remaining > 0 {
		maxToRead := min(blockLen, remaining)
		old := cursor
		_, cursor = randomwriter.ReadIntsFromFile(blockBuf[:maxToRead], inPath, cursor)
		got := cursor - old
		if got == 0 {
			break
		}
		writeInts(blockBuf[:got], outWriter)
		remaining -= got
	}
}

func writeInts(fromSlice []int, outWriter *bufio.Writer) {
	byteIntBuf := make([]byte, 8)
	for _, v := range fromSlice {
		binary.LittleEndian.PutUint64(byteIntBuf, uint64(v))
		if _, err := outWriter.Write(byteIntBuf); err != nil {
			panic(err)
		}
	}
}

// for when ping-ponging ends with sorted data in tempName isntead of input file
func copyFile(srcPath, dstPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// verify the integers in file are sorted in ascending order
func VerifyFileSorted(path string) {
	fileDone := false
	buf := make([]int, 1<<27) //MiB of 64-bit ints
	var currInt = -1
	count := 0
	offset := 0

	for !fileDone {
		fileDone, offset = randomwriter.ReadIntsFromFile(buf, path, count)
		if offset == -1 {
			break
		}

		for i := 0; i < offset - count; i++ {
			if currInt <= buf[i] {
				currInt = buf[i]
			} else {
				fmt.Println("Sequence not correctly ordered at integerIdx", i)
				fmt.Println(currInt, buf[i])
				os.Exit(2)
			}
		}
		count = offset

	}
	fmt.Println("Sorted Sequence Verified:", count, "integers correctly ordered")
}