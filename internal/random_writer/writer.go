package randomwriter

import (
	"bufio"
	"encoding/binary"
	"io"
	"log"
	"math/rand"
	"os"
)

func RandomNumbers(seed int, num int, n int) []int {
	r := rand.New(rand.NewSource(int64(seed)))
	seq := make([]int, num)
	for i := range num {
		seq[i] = r.Intn(n)
	}
	return seq
}

func WriteRandomFile(seed int, numInts int, path string) {
	//initialize random state
	r := rand.New(rand.NewSource(int64(seed)))

	//initialize data-file, get handle & defer closing
	file, err := os.Create("data/random_integers")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	//stream to file
	bw := bufio.NewWriter(file)
	// println("Buffer size in bytes:", bw.Size())

	buf := make([]byte, 8)
	for range numInts {
		v := r.Int63()
		binary.LittleEndian.PutUint64(buf, uint64(v))
		if _, err := bw.Write(buf); err != nil {panic(err)}
	}
	bw.Flush()
}

/* 
Reads 64-bit integers to slice "to" and returns offset for next read.
startAt represents the integer position starting from 0 to n-1.
memory footprint is twice the amount of bytes of to, since buffer.
Could be reduced with unsafe loading directly into to
*/
func ReadIntsFromFile(to []int, path string, startAt int) (fileDone bool, offset int) {
    numInts := len(to)
    if numInts == 0 {
        return false, startAt
    }

    file, err := os.Open(path)
    if err != nil {
        panic(err)
    }
    defer file.Close()

    buf := make([]byte, numInts*8)

    n, err := file.ReadAt(buf, int64(startAt)*8)
    if err != nil && err != io.EOF {
        panic(err)
    }

    readInts := n / 8
    for i := range readInts {
        off := i * 8
        v := binary.LittleEndian.Uint64(buf[off : off+8])
        to[i] = int(v)
    }

    if readInts == 0 {
        return true, -1
    }
    if readInts < numInts {
        return true, startAt + readInts
    }

    return false, startAt + readInts
}
