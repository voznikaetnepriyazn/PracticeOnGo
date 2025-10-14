package main

func IsTriangleExist(a, b, c int) bool {
	if a+b > c || a+c > b || b+c > a {
		return true
	}
	return false
}
