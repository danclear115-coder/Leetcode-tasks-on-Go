package main

import "fmt"

func prevCheck(nums []int, k int) bool {

	for _, number := range nums {
		if number < k {
			return true
		}
	}

	return false

}

func findMax(nums []int) int {

	max := nums[0]

	for _, number := range nums {
		if number > max {
			max = number
		}
	}

	return max

}

func isInclude(order []int, num int) bool {

	for _, number := range order {
		if number == num {
			return true
		}
	}

	return false

}

func minOperations(nums []int, k int) int {

	counter := 0

	if prevCheck(nums, k) {
		return -1
	}

	max := findMax(nums)
	order := []int{}

	for i := k; i <= max; i++ {
		order = append(order, i)
	}

	for i := 0; i < len(order); i++ {
		if order[i] != k && isInclude(nums, order[i]) {
			counter++
		}
	}

	return counter

}

func main() {
	fmt.Println(minOperations([]int{9, 7, 5, 3}, 1))
}
