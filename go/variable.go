package main

import "fmt"

func main() {
	name := "kk"
	age := 30
	num1 := 10
	num2 := 20
	fmt.Printf("My name is %s and age is %d\n", name, age)

	fmt.Println("\n--- Arithmetic Operations ---")
	fmt.Println("Sum:", num1+num2)
	fmt.Println("Product:", num1*num2)
	fmt.Println("Remainder:", num1%num2)
	fmt.Println("Difference:", num1-num2)
	fmt.Println("Division:", float64(num1)/float64(num2))

	fmt.Println("\n--- Powers ---")
	fmt.Println("Square of a:", num1*num2)
	fmt.Println("Cube of b:", num2*num2*num2)
}
