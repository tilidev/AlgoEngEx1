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
	println("Buffer size in bytes:", bw.Size())

	buf := make([]byte, 8)
	for range numInts {
		v := r.Int63()
		binary.LittleEndian.PutUint64(buf, uint64(v))
		if _, err := bw.Write(buf); err != nil {panic(err)}
	}
	bw.Flush()
}

/* Reads 64-bit integers to slice "to" and returns offset for next read
*/
func ReadIntsFromFile(to []int, path string, startAt int) int {
	numInts := len(to)
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	r := bufio.NewReaderSize(file, 64*numInts)
	intBuf := make([]byte, 8)

	offset := startAt
	for i := range to {
		_, err := io.ReadFull(r, intBuf)
		if err == io.EOF { // only if no bytes were read
			offset = -1
			break
		}
		if err != nil {
			panic(err)
		}

		v := binary.LittleEndian.Uint64(intBuf)
		to[i] = int(v) //TODO this might lead to unpredicted behavior when compiling on non-64-bit targets
		offset++
	}
	return offset
}