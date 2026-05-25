package main

import (
	"fmt"
	"io"
	"os"
)

// 以字节大小读取一个文件
func readFileByBytes() {
	f, err := os.Open("./三字经.txt")
	var content [1024]byte  // 每次读取 128 字节
	if err != nil {
		fmt.Println(err)
	} else {
		for {
			n, err := f.Read(content[:])
			if err == io.EOF {
				fmt.Println("\n文件读取完毕")
				break
			}
			fmt.Println(string(content[:n]))
		}
	}
	defer f.Close()
}

// 读取整个文件内容
func readAllContent() {
	content, err := os.ReadFile("./三字经.txt")
	if err == nil {
		fmt.Println(string(content))
	}
}

func main() {
	//readFileByBytes()
	readAllContent()
}