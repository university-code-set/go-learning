/*
 *一个类型实现多个接口
 */
package main

import "fmt"

type Person struct {
	name string
}

type Runner interface {
	run()
}

type Eater interface {
	eat()
}

// Person 实现了 run 接口
func (p *Person) run() {
	fmt.Println(p.name, "会跑步")
}

// Person 实现了 eat 接口
func (p *Person) eat() {
	fmt.Println(p.name, "会吃饭")
}

func Eat(e Eater) {
	e.eat()
}

func Run(r Runner)  {
	r.run()
}

func main()  {
	var person = &Person{"博尔特"}
	Eat(person)
	Run(person)
}
