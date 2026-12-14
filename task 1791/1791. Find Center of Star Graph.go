package main

import "fmt"

func isInclude(nums []int, number int) bool {

	for _, num := range nums {
		if num == number {
			return true
		}
	}

	return false

}

func findCenter(edges [][]int) int {

	if isInclude(edges[1], edges[0][0]) {
		return edges[0][0]
	} else {
		return edges[0][1]
	}

}

func main() {
	fmt.Println(findCenter([][]int{{1, 2}, {5, 1}, {1, 3}, {1, 4}}))
}
