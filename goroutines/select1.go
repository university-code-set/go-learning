package main

func main() {
	var ch = make(chan int, 1)
	for i := 0; i < 5; i++ {
		// 在 select 作用域内自动匹配并切换合适的条件然后执行对应的语句
		select {
		case x := <-ch:
			println(x)
		case ch <-i:
		}
	}
}
