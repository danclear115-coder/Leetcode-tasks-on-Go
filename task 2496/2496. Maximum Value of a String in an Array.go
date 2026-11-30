package main

import (
	"fmt"
	"strconv"
)

func isStringNum(symbol rune) bool {

	nums := []rune{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}

	for _, number := range nums {
		if number == symbol {
			return true
		}
	}

	return false

}

func checkString(str string) bool {

	for _, letter := range str {
		if !isStringNum(letter) {
			return false
		}
	}

	return true

}

func maximumValue(strs []string) int {

	max := 0

	for _, str := range strs {

		length := 0

		if !checkString(str) {
			length = len(str)
		} else {

			num, _ := strconv.Atoi(string(str))

			length = num

		}

		if length > max {
			max = length
		}
	}

	return max

}

func main() {
	fmt.Println(maximumValue([]string{"1","01","001","0001"}))
}
