package main

import (
	"time"
)
import "sync"

var wg sync.WaitGroup

func _print(num int) {
	defer wg.Done()
	time.Sleep(1 * time.Second)  // 休息一秒钟
	println(num)
}

func main() {
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go _print(i)
	}
	wg.Wait()
}
