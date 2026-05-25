package main

import "fmt"

type student struct {
	name string
	age  int
}

func main() {
	m := make(map[string]*student)
	stus := []student {
		{name: "小王子", age: 18},
		{name: "娜扎", age: 23},
		{name: "大王八", age: 9000},
	}

	for _, stu := range stus {
		m[stu.name] = &stu  // 在 1.22版本之前，每次不会新开辟内存；在1.22版本之后，每次开辟一个新的内存
	}
	for k, v := range m {
		fmt.Println(k, "=>", v.name)
	}
}