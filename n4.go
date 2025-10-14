package main

func IsSimple(n int) bool {
	return n%n == 0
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
