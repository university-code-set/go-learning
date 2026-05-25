package main

import "fmt"

// Speaker 接口定义了一个 speak 方法
type Speaker interface {
	speak()
}

type Dog struct {
	name string
}

type Cat struct {
	name string
}

// Dog 类型实现了 speak 接口
func (d *Dog) speak() {
	fmt.Printf("%s 会汪汪汪\n", d.name)
}

// Cat 类型实现了 speak 接口
func (c Cat) speak() {
	fmt.Printf("%s 会喵喵喵\n", c.name)
}

func Speak(s Speaker) {
	s.speak()
}

func main() {
	//var dogSpeaker Speaker = &Dog{name: "哈士奇"}
	//var catSpeaker Speaker = &Cat{name: "金渐层"}
	//dogSpeaker.speak()  // 不关注对象本身，而只关注该对象的行为
	//catSpeaker.speak()  // 不关注对象本身，而只关注该对象的行为
	Speak(&Dog{name: "哈士奇"})  // 由于Dog中实现的speak方法是指针接收者，所以这里也必须是一个指针
	Speak(Cat{name: "金渐层"})  // Cat实现的speak的接收者是一个结构体，既可以传一个指针也可以传一个结构体
}
