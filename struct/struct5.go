package main

import (
	"encoding/json"
	"fmt"
)

type Student struct {
	Name string `json:"name"`  // 序列化时将键名换成 name，并且结构体的该变量首字母一定要大写
	Age int `json:"age"`  // 序列化时将键名换成 age，并且结构体的该变量首字母一定要大写
}

func main() {
	var studentStruct = Student{
		Name: "张三",
		Age: 19,
	}
	// 序列化
	var data, err = json.Marshal(studentStruct)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(string(data))
	}
	// 反序列化
	var studentJSON = new(Student)
	err = json.Unmarshal(data, studentJSON)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(*studentJSON)
	}
}
