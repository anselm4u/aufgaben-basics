package main

import "fmt"

func main() {
	for i := 1; i < 10; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("Fizzbuzz")
		} else if i%3 == 0 {
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}
}

func Fizzbuzz() {
	for i := 1; i <= 15; i++ {
		switch {
		case i%3 == 0 && i%5 == 0:
			fmt.Println("FizzBuzz")
			fallthrough
		case i%3 == 0:
			fmt.Println("Fizz")

			fallthrough
		case i%5 == 0:
			fmt.Println("Buzz")
			fallthrough

		default:
			fmt.Println(i)
		}
	}
}
