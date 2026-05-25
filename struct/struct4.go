package main

import "fmt"

type Animal struct {
	Name string  // 首字母大写表示能被外部访问
}

type Dog struct {
	*Animal  // *父结构体 实现继承
}

func (a *Animal) speak() {
	fmt.Println("动物会叫")
}

func (d *Dog) speak() {
	fmt.Println("狗会汪汪汪")
}

func main() {
	var animal = Animal{Name: "我是动物的父类"}
	var dog = Dog{
		&Animal{
			Name: "哈士奇",
		},
	}
	dog.Animal.Name = "哈士奇"
	animal.speak()
	dog.speak()
	fmt.Println(animal.Name)
	fmt.Println(dog.Animal.Name)
}
