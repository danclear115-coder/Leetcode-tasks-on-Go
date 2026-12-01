package main

import "fmt"

func findMin(nums []int) int {

	min := nums[0]

	for _, number := range nums {
		if number < min {
			min = number
		}
	}

	return min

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

func isInclude(nums []int, num int) bool {

	for _, number := range nums {
		if number == num {
			return true
		}
	}

	return false

}

func missingNumber(nums []int) int {
	
	if !isInclude(nums, 0) {
		return 0
	}
 
	max, min := findMax(nums), findMin(nums)

	elementsInRange := []int{}

	for i := min; i < max; i++ {
		elementsInRange = append(elementsInRange, i)
	}

	for i := 0; i < len(elementsInRange); i++ {
		if !isInclude(nums, elementsInRange[i]) {
			return elementsInRange[i] 
		}
	}

	return max+1

}

func main() {
	fmt.Println(missingNumber([]int{9,6,4,2,3,5,7,0,1}))
}
