package main

import "fmt"

type course struct {
	courseName string
	location string
}

// 结构体的构造函数
func newCourse(name string, location string) *course {
	return &course{
		courseName: name,
		location: location,
	}
}

// 结构体的方法，接收者类型为指针，调用者的地址，类似this、self
//func (c *course) detail() string {
//	return c.courseName + "是一门可以锻炼身体的体育课"
//}

// 接收者类型为结构体的实例，不是原来的调用者，是它的一个拷贝
func (c course) detail() string {
	return c.courseName + "是一门可以锻炼身体的体育课"
}

// 接收者可以是任意类型
type myInt int
func (i myInt) detail() string {
	return "this is my define integer"
}

func main() {
	var c = newCourse("足球课", "操场")
	fmt.Println(c.detail())

	var myint myInt
	fmt.Println(myint.detail())
}
