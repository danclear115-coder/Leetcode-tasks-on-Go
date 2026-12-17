package main

import "fmt"

func searchRange(nums []int, target int) []int {

	firstPosition, flag := 0, false

	for i := 0; i < len(nums); i++ {
		
		if nums[i] == target && !flag {
			firstPosition, flag = i, true
		} else if nums[i] == target && flag {
			return []int{firstPosition, i}
		}

	}

	return []int{-1, -1}

}

func main() {
	fmt.Println(searchRange([]int{5, 7, 7, 8, 8, 10}, 8))
}
