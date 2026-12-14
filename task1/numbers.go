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

// IsPerfect reports whether the sum of the proper divisors of n equals n.
// Divisors are taken in pairs (i, n/i), so the loop stops at sqrt(n).
func IsPerfect(n int) bool {
	if n < 2 {
		return false
	}
	sum := 1
	for i := 2; i*i <= n; i++ {
		if n%i != 0 {
			continue
		}
		sum += i
		if j := n / i; j != i {
			sum += j
		}
	}
	return sum == n
}

// IsArmstrong reports whether n equals the sum of its digits,
// each raised to the number of digits.
func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}
	k := 0
	for x := n; x > 0; x /= 10 {
		k++
	}
	if k == 0 {
		k = 1
	}

	sum := 0
	for x := n; x > 0; x /= 10 {
		d := x % 10
		pow := 1
		for i := 0; i < k; i++ {
			pow *= d
		}
		sum += pow
	}
	return sum == n
}

func power(p, k int) string {
	if k == 1 {
		return strconv.Itoa(p)
	}
	return strconv.Itoa(p) + "^" + strconv.Itoa(k)
}
