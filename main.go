package main

import (
	"fmt"
	"time"
)

// var oneSecond = 1 * time.Second

func printWhenOdd() {
	fmt.Println("  [++]")
	fmt.Println("=~|  |~=")
	fmt.Println("  [||]")
}

func printWhenEven() {
	fmt.Println("  [++]")
	fmt.Println(" =|  |=")
	fmt.Println("  [||]")
}
func main() {

	for i := 0; i < 1000; i++ {
		if (i+1)%2 == 0 {
			printWhenEven()
		} else {
			printWhenOdd()
		}
		fmt.Println()
		time.Sleep(500 * time.Millisecond)
	}
}
