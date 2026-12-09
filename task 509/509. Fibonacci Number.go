package main

import "fmt"

func fib(n int) int {

	counter := 0

	a, b, c := 0, 1, 1

	for counter + 1 < n {
		c = a + b
		a = b
		b = c
		counter++
	}

	return c

}

func main() {
	fmt.Println(fib(4))
}
