package main

import "fmt"

func increment() func() {
	i := 1
	fmt.Println("1st func")
	return func() {
		i+=1
		fmt.Println(i)
	}
}

func main(){
	x:=increment()
	x()
	x()
}