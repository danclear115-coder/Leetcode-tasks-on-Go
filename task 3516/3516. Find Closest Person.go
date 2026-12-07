package main

import "fmt"

func findClosest(x int, y int, z int) int {

	path1, path2 := z-x, z-y

	if path1 < 0 {
		path1 *= -1
	}

	if path2 < 0 {
		path2 *= -1
	}

	if path1 < path2 {
		return 1
	} else if path1 > path2 {
		return 2
	}

	return 0

}

func main() {
	fmt.Println(findClosest(17, 19, 1))
}
