package main

import "fmt"

func reduce() func(int) int {
	var sum = 0
	return func(num int) int {
		sum += num
		return sum
	}
}

func f1() int {
	// 5
	// 匿名函数内部的x是外部函数中的x，不影响返回值
	x := 5
	defer func() {
		x++
	}()
	return x
}

func f2() (x int) {
	// 6
	// 匿名函数内部的x是返回值中的x
	defer func() {
		x++
	}()
	return 5
}

func f3() (y int) {
	// 5
	// 首先将x的值赋给y，而在内部函数修改的是x，所以还是返回5
	x := 5
	defer func() {
		x++
	}()
	return x
}

func f4() (x int) {
	// 5
	// defer函数内部的x是返回值x的一个拷贝，不会对其产生影响
	defer func(x int) {
		x++
	}(x)
	return 5
}

func main() {
	//var r = reduce()
	//fmt.Println(r(10))
	//fmt.Println(r(20))
	//fmt.Println(r(50))
	x := 1
	y := x
	y = 99
	fmt.Println(x)
	fmt.Println(y)
}
