package main

import (
	"strconv"
)

func ArmstrongNumber(k int) []int {
	arr := make([]int, 0)
	for i := 1; i < k; i++ {
		str := strconv.Itoa(i)
		lenOfStr := len(str)
		sum := 0
		for _, j := range str {
			jToInt := int(j - '0')
			sum += jToInt
		}
		if sum^lenOfStr == i {
			arr = append(arr, i)
		}
	}
	return arr
}
