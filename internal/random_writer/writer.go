package randomwriter

import "math/rand"

func RandomNumbers(seed int, num int) []int {
	r := rand.New(rand.NewSource(int64(seed)))
	seq := make([]int, num)
	for i := range num {
		seq[i] = r.Int()
	}
	return seq
}