package main

import "fmt"

type Person struct {
	name   string
	age    int8
	dreams []string
}

func (p *Person) SetDreams(dreams []string) {
	// 这样是让p的dreams指向dreams的内存地址，当dreams发生改变，p.dreams也会发生改变
	//p.dreams = dreams

	// 用下面的做法就不会出现上面的问题
	p.dreams = make([]string, len(dreams))
	copy(p.dreams, dreams)
}

func main() {
	p1 := Person{name: "小王子", age: 18}
	data := []string{"吃饭", "睡觉", "打豆豆"}
	p1.SetDreams(data)
	data[1] = "不睡觉"
	fmt.Println(p1.dreams)
}