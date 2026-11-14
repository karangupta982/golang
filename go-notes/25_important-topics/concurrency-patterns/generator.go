package main

import "fmt"

func generator() <-chan int{
	data := make(chan int)

	go func(){
		defer close(data)
		for i:=0;i<5;i++{
			data <- i
		}
	}()

	return data

}

func main(){
	datalines := generator()

	for dl:= range datalines{
		fmt.Print(dl)
	}
	
}