/*
 * 空接口
 */
package main

import "fmt"

type Any interface {}

// 空接口作为函数的参数可以接收任意类型的参数
func test(arg Any) {
	fmt.Println(arg)
}

func main() {
	var a Any  // 空接口类型可以接收任意类型的值
	a = 100
	fmt.Println(a)
	a = "你好"
	fmt.Println(a)
	test(99)
	test('9')

	var anyValueDict = make(map[string]Any)  // 空接口作为字典的值，可以接收任意类型的值
	anyValueDict["name"] = "张三"
	anyValueDict["age"] = 10
	fmt.Println(anyValueDict)
}
