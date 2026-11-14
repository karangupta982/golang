package main

import "fmt"


func generator() <-chan int{
	output := make(chan int)

	go func(){
		defer close(output)

		for i:=0;i<6;i++{
			output <- i
		}
	}()

	return output

}

func square(input <-chan int) <-chan int{
	output := make(chan int)

	go func(){
		defer close(output)
		for in:= range input{
			square(in)
		}
	}()

	return output
}

func multiply(input <-chan int) <-chan int{
	output := make(chan int)

	go func(){
		defer close(output)

		for in := range input{
			output <- in*2
		}
	}()
	return output
}

func main(){
	numbers:= generator()

	squared:= square(numbers)

	twoMultipler := multiply(squared)

	result := multiply(twoMultipler)

	for num:= range result{
		fmt.Print(num)
	}
}