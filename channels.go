package main

import "fmt"

func square(ch chan int, side int) {
	ch <- side * side
}
func RunChannel() {
	ch := make(chan int)
	// buffered channel ch := make(chan int, 3)
	go square(ch, 5)
	res := <-ch
	fmt.Println(res)
}
