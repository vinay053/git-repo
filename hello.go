package main

import "fmt"

func main() {
	fmt.Println("hellow")
	for i := range 10 {
		fmt.Println(i)
		i += 1
	}
}
