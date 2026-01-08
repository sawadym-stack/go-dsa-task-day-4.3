package main

import "fmt"

func isValid(s string) bool {
	stack := []rune{}
	bracketMap := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, ch := range s {
		if ch == '(' || ch == '{' || ch == '[' {
			stack = append(stack, ch)
		} else {
			if len(stack) == 0 {
				return false
			}

			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if bracketMap[ch] != top {
				return false
			}
		}
	}
	return len(stack) == 0
}


func nextGreaterElement(nums1 []int, nums2 []int) []int {
	nextGreater := make(map[int]int)
	stack := []int{}

	// Process nums2
	for _, num := range nums2 {
		for len(stack) > 0 && num > stack[len(stack)-1] {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			nextGreater[top] = num
		}
		stack = append(stack, num)
	}

	// Remaining elements have no next greater
	for _, num := range stack {
		nextGreater[num] = -1
	}

	// Build result for nums1
	result := make([]int, len(nums1))
	for i, num := range nums1 {
		result[i] = nextGreater[num]
	}

	return result
}

func main() {
	fmt.Println(isValid("()"))        
	fmt.Println(isValid("()[]{}"))   
	fmt.Println(isValid("(]"))        
	fmt.Println(isValid("([)]"))      
	fmt.Println(isValid("{[]}"))     
	
	fmt.Println(nextGreaterElement(
		[]int{4, 1, 2},
		[]int{1, 3, 4, 2},
	)) 
}
