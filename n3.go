package main

import (
	"fmt"
	"strconv"
)

func NotExceedN(n int) int {
	for a := n; a > 0; a-- {
		flag := true
		b := strconv.Itoa(a)
		for _, c := range b {
			d := int(c - '0') //d := strconv.Atoi(c)
			if d == 0 {
				flag = false
				break
			}

			if a%d != 0 {
				flag = false
				break
			}
		}
		if flag {
			return a
		}
	}
	return 0
}

func main() {
	fmt.Println(NotExceedN(100))
}
