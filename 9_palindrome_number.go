package main

func isPalindrome(x int) bool {
	if x < 0 || (x % 10 == 0 && x != 0) {
		return false
	}

	reverse := 0 
	original := x

	for x > 0 {
		lastDigit := x % 10
		reverse = (reverse * 10) + lastDigit

		x = x / 10
	}

	return original == reverse
}