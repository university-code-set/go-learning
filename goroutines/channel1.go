/*
 * 单向通道
 * <- chan int  只接收通道，只能接收不能发送
 * chan <- int  只发送通道，只能发送不能接收
 */
package main

// 生产者
// 返回一个接收通道
func producer() <-chan int {
	var ch = make(chan int, 2)
	go func() {
		for i := 0; i < 10; i++ {
			if i % 2 == 0 {
				ch <-i  // 将 i 发送给 ch 通道
			}
		}
		close(ch)  // 任务发送完毕后关闭通道
	}()
	return ch
}

// 消费者
// 接收一个接收通道
func consumer(ch <-chan int) int {
	var res = 0
	for i := range ch {
		res += i
	}
	return res
}

func main() {
	ch := producer()
	res := consumer(ch)
	println(res)
}
