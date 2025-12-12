package main

import (
	"fmt"
	"sync"
)

func main() {
	input := []int{1, 2, 3, 4, 5, 10, 15, 20}

	var wg sync.WaitGroup

	for _, num := range input {
		wg.Add(1)

		if num%2 == 0 {
			go func(n int) {
				defer wg.Done()
				fmt.Println(n, "is Even")
			}(num)
		} else {
			go func(n int) {
				defer wg.Done()
				fmt.Println(n, "is Odd")
			}(num)
		}
		wg.Wait()
	}
}
