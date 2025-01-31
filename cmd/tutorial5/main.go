package main

import (
	"fmt"
	"strings"
)

func calcSquare(numbers []int) []int {
	squares := []int{}
	for _, v := range numbers {
		squares = append(squares, v*v)
	}
	return squares

}

func calcSquareDois(numbers []int) ([]int, bool) {
	squares := []int{}
	for _, v := range numbers {
		squares = append(squares, v*v)
	}
	return squares, true

}

func printStrings(s string, names ...string) {
	fmt.Println(s)
	for _, value := range names {
		fmt.Printf("%s, ", value)
	}

}

func printStringsDois(names ...string) (names_c []string) {
	names_c = []string{} //since type of it is already declared in the return of func, I cant use the short hand
	for _, value := range names {
		names_c = append(names_c, strings.ToUpper(value))
	}
	return
}

// RECURSÃO
func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)

}

func printRecursive(n int) {
	if n == 0 {
		return
	} //BASE CASE is necessary to stop recursion

	/*fmt.Print(n)
	printRecursive(n - 1)
	*/ //Print from Maior to Menor

	printRecursive(n - 1)
	fmt.Print(n) //Printa Menor to Maior

}

func main() {
	nums := [3]int{10, 20, 15}
	fmt.Println(calcSquare(nums[:]))
	fmt.Println("Dois")

	numsDois := [3]int{10, 20, 15}
	fmt.Println(calcSquareDois(numsDois[:]))

	fmt.Println("Tres")
	printStrings("Hey there", "Joe", "Monica", "Gunther")

	fmt.Println("\nQuatro")
	result := printStringsDois("Joe", "Monica", "Gunther")
	fmt.Println(result)

	fmt.Println(fact(5))
	printRecursive(5)

}
