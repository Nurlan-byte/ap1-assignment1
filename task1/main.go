package main

import "fmt"

func main() {
	for _, n := range []int{360, 97, 1001, 1024, 1} {
		fmt.Println(Factorize(n))
	}

	const limit = 10000

	fmt.Printf("Perfect numbers up to %d:", limit)
	for n := 1; n <= limit; n++ {
		if IsPerfect(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()

	fmt.Printf("Armstrong numbers up to %d:", limit)
	for n := 1; n <= limit; n++ {
		if IsArmstrong(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
}
