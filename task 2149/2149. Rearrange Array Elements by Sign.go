package main

import "fmt"

func rearrangeArray(nums []int) []int {

	result := []int{}

	positive, unPositive := []int{}, []int{}

	for _, number := range nums {
		if number > 0 {
			positive = append(positive, number)
		} else {
			unPositive = append(unPositive, number)
		}
	}

	for i := 0; i < len(positive); i++ {
		result = append(result, positive[i], unPositive[i])
	}

	return result

}

func main() {
	fmt.Println(rearrangeArray([]int{-1, 1}))
}
