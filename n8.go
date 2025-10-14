package main

func Max(a, b, c int) int {
	if a > b && a > c {
		return a

	} else if b > a && b > c {
		return b
	}
	return c
}

func IsObtuseTriangle(a, b, c int) bool {
	d := Max(a, b, c)
	if d == a && a^2 > b^2+c^2 {
		return true

	} else if d == b && b^2 > a^2+c^2 {
		return true

	} else if d == c && c^2 > a^2+b^2 {
		return true
	}
	return false
}
