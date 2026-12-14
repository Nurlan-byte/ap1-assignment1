package main

import (
	"strconv"
	"strings"
)

// Factorize returns n written as a product of prime powers, e.g. "360 = 2^3 * 3^2 * 5".
func Factorize(n int) string {
	if n < 2 {
		return strconv.Itoa(n) + " has no prime factors"
	}

	var parts []string
	rest := n
	for p := 2; p*p <= rest; p++ {
		if rest%p != 0 {
			continue
		}
		k := 0
		for rest%p == 0 {
			rest /= p
			k++
		}
		parts = append(parts, power(p, k))
	}
	if rest > 1 {
		parts = append(parts, strconv.Itoa(rest))
	}

	return strconv.Itoa(n) + " = " + strings.Join(parts, " * ")
}

func power(p, k int) string {
	if k == 1 {
		return strconv.Itoa(p)
	}
	return strconv.Itoa(p) + "^" + strconv.Itoa(k)
}
