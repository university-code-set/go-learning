package main

import "os"

func main() {
	f, err := os.OpenFile("./test.txt", os.O_CREATE|os.O_WRONLY, 04)
	if err == nil {
		f.WriteString("hello")
	}
	defer f.Close()
}
