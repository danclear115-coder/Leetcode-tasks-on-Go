package main

import "fmt"

func findMax(nums []int) int {

	max := nums[0]

	for _, num := range nums {
		if max < num {
			max = num
		}
	}

	return max

}

func findMin(nums []int) int {

	min := nums[0]

	for _, num := range nums {
		if min > num {
			min = num
		}
	}

	return min

}

func smallestRangeI(nums []int, k int) int {

	min, max := findMin(nums), findMax(nums)

	if (max-k)-(min+k) < 0 {
		return 0
	} else {
		return (max - k) - (min + k)
	}

}

func main() {
	fmt.Println(smallestRangeI([]int{1, 2, 9, 10}, 2))
}
