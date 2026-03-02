package main

import (
	"fmt"
	"time"
)

func printMessage(msg string) {
	for i := 0; i < 3; i++ {
		fmt.Println(msg)
		time.Sleep(1 * time.Millisecond)
	}
}

func RunGoRoutines() {
	go printMessage("Hello")
	printMessage("World")
}
