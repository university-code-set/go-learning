package main

import "sync"

var sum = 0
var _wg sync.WaitGroup
var lock sync.Mutex  // 互斥锁

func add() {
	for i := 1; i < 10000; i++ {
		lock.Lock()
		sum += i
		lock.Unlock()
	}
	_wg.Done()
}

func main() {
	_wg.Add(2)

	go add()
	go add()

	_wg.Wait()
	println(sum)
}
