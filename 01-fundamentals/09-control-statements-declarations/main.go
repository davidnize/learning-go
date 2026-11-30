package main

import "fmt"

func main() {
	i, j := 0, 3

	for {
		i, j = i+50, j*j

		fmt.Println(i, j)

		if j > i {
			break
		}
	}
}
