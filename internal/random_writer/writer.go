package randomwriter

import (
	"bufio"
	"encoding/binary"
	"log"
	"math/rand"
	"os"
)

func RandomNumbers(seed int, num int) []int {
	r := rand.New(rand.NewSource(int64(seed)))
	seq := make([]int, num)
	for i := range num {
		seq[i] = r.Int()
	}
	return seq
}

func WriteFile(seed int, numInts int, path string) {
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

	buf := make([]byte, 4)
	for range numInts {
		v := r.Int31()
		binary.LittleEndian.PutUint32(buf, uint32(v))
		if _, err := bw.Write(buf); err != nil {panic(err)}
	}
	bw.Flush()
}