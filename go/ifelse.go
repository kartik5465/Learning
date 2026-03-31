package main

import (
	"fmt"
)

func main() {
	num := 0
	num1 := 10
	num2 := 20
	numdiv := 15

	if num%2 == 0 {
		fmt.Println("Even number")
	} else {
		fmt.Println("Odd number")
	}

	if num > 0 {
		fmt.Println("It's positive")
	} else if num == 0 {
		fmt.Println("It's Zero")
	} else {
		fmt.Println("It's Negative")
	}

	if num1 > num2 {
		fmt.Println("Num1 is greater")
	} else if num1 < num2 {
		fmt.Println("Num2 is greater")
	} else {
		fmt.Println("Both are equal")
	}

	if numdiv%5 == 0 && numdiv%3 == 0 {
		fmt.Println("FizzBuzz")
	} else if numdiv%5 == 0 {
		fmt.Println("Buzz")
	} else if numdiv%3 == 0 {
		fmt.Println("Fizz")
	} else {
		fmt.Println("Not divisible by 3 or 5")
	}

	for i := 1; i <= 20; i++ {
		if i%3 == 0 {
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else if i%5 == 0 && i%3 == 0 {
			fmt.Println("FizzBuzz")
		} else {
			fmt.Println(i)
		}
	}
}
