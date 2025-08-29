package main

import "fmt"

//创建一个“deck”的类
//是一个字符串类型的切片
type deck []string

func (d deck) Print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}
