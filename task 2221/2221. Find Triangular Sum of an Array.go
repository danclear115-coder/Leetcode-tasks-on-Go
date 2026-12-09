package main

import "fmt"

func triangularSum(nums []int) int {

	for len(nums) > 1 {

		newSlice := []int{}

		for i := 0; i < len(nums); i++ {
			if i+1 < len(nums) {
				newNum := (nums[i]+nums[i+1]) % 10
				newSlice = append(newSlice, newNum)
			}
		}

		nums = newSlice

	}

	return nums[0]

}

func main() {
	fmt.Println(triangularSum([]int{1, 2, 3, 4, 5}))
}
