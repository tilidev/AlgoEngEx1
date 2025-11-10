package main

import randomwriter "tilioschulze/extsort/internal/random_writer"

func main() {
	println("Hello World!")
	seq := randomwriter.RandomNumbers(42, 4)
	for i := range seq {
		println(seq[i])
	}
}
