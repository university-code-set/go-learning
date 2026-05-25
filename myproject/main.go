package main

import "fmt"
import "myproject/mypkg"

func main()  {
	fmt.Println("这是我的一个Go自定义包")
	print(mypkg.Add(1, 2))
}