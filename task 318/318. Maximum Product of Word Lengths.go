package main

import "fmt"

func stringCheck(str1 string, str2 string) bool {

	for a := 0; a < len(str1); a++ {
		for b := 0; b < len(str2); b++ {
			if str1[a] == str2[b] {
				return false
			}
		}
	}

	return true

}

func maxProduct(words []string) int {

	max := 0

	for a := 0; a < len(words); a++ {
		for b := a + 1; b < len(words); b++ {
			if stringCheck(words[a], words[b]) {
				if len(words[a]) > len(words[b]) {
					if max < len(words[a])*len(words[b]) {
						max = len(words[a]) * len(words[b])
					}
				} else {
					if max < len(words[b])*len(words[a]) {
						max = len(words[b]) * len(words[a])
					}
				}
			}
		}
	}

	return max

}

func main() {
	fmt.Println(maxProduct([]string{"a","ab","abc","d","cd","bcd","abcd"}))
}
