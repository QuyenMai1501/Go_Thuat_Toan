package main

import "fmt"

func main() {
	fmt.Println(isValid("()[]{}"))
	fmt.Println(isValid("(]"))
	fmt.Println(isValid("([{}])"))
	fmt.Println(isValid("((("))
	fmt.Println(isValid(")("))
	fmt.Println(isValid("''"))
}

func isValid(s string) bool {
	c := map[rune]rune{')': '(', ']': '[', '}': '{'}
	stack := []rune{}

	for _, ch := range s {
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != c[ch] {
				return false
			}
			stack = stack[:len(stack)-1]
		default:
			return false
		}
	}
	return len(stack) == 0
}
