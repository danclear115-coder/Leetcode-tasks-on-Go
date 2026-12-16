package main

import "fmt"

func finalValueAfterOperations(operations []string) int {
    
	result := 0

	for _, element := range operations {
		if element == "X++" || element == "++X" {
			result++
		} else {
			result--
		}
	}

	return result

}

func main() {
	fmt.Println(finalValueAfterOperations([]string{"X++","++X","--X","X--"}))
}
