package main

func IsSimple(n int) bool {
	if n == 1 {
		return true
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func ThreeDigitNumber() []int {
	arr := make([]int, 0)
	for i := 100; i < 1000; i++ {
		if IsSimple(i) {
			arr = append(arr, i)
		}
	}
	return arr
}
