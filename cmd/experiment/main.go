package main

import "runtime/debug"


const MEM_LIMIT int64 = 2<<30; // 2 GiB

func main() {
	debug.SetMemoryLimit(MEM_LIMIT)
}