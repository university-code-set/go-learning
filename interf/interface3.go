/*
 * 接口组合
 */
package main

import "fmt"

type Jumper interface {
	jump()
}

type Watcher interface {
	watch()
}

// WatcherAndJumper 接口组合了 Jumper 和 Watcher 的接口
// 它拥有 Jumper 和 Watcher 的所有方法
// 并且独自拥有 listen 方法
type WatcherAndJumper interface {
	listen()
	Jumper
	Watcher
}

// WAndJ 能同时调用 watch、jump、listen 方法
func WAndJ(wj WatcherAndJumper) {
	wj.watch()
	wj.jump()
	wj.listen()
}

type SuperMan struct {
	name string
}

func (s *SuperMan) watch() {
	fmt.Println(s.name, "有千里眼")
}

func (s *SuperMan) jump() {
	fmt.Println(s.name, "能跳十万八千里")
}

func (s *SuperMan) listen() {
	fmt.Println(s.name, "能耳听八方")
}

func main()  {
	WAndJ(&SuperMan{"孙悟空"})
}
