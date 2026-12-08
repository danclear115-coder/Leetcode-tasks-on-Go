package main

import "fmt"

func getMax(nums []int) int {

	max := nums[0]

	for _, num := range nums {
		if max < num {
			max = num
		}
	}

	return max

}

func minMoves(nums []int) int {

	counter, max := 0, getMax(nums)

	for _, num := range nums {
		counter += max - num
	}

	return counter
    
}

func main() {
	fmt.Println(minMoves([]int{2, 1, 3}))
}
