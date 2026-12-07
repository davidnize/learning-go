package main

import "fmt"

func main() {
	i, j := 0, 3

	for {
		i, j = i+50, j*j

		if j < i {
			fmt.Println(i, j)
		} else {
			break
		}
	}
}
