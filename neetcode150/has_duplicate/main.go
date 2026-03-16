package main

import "fmt"

func main() {
	fmt.Println(hasDuplicate([]int{1, 2, 3, 1}))                   // true
	fmt.Println(hasDuplicate([]int{1, 2, 3, 4}))                   // false
	fmt.Println(hasDuplicate([]int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2})) // true
}

func hasDuplicate(nums []int) bool {
	m := map[int]bool{}
	for i := 0; i < len(nums); i++ {
		if m[nums[i]] {
			return true
		}
		m[nums[i]] = true
	}
	return false
}
