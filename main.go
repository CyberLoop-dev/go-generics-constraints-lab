package main

import "fmt"

type Number interface {
	~int | ~int64 | ~float64
}

type Ordered interface {
	~int | ~int64 | ~float64 | ~string
}

type UserID int
type Price float64

func Sum[T Number](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

func Min[T Ordered](values []T) (T, bool) {
	var zero T
	if len(values) == 0 {
		return zero, false
	}
	best := values[0]
	for _, value := range values[1:] {
		if value < best {
			best = value
		}
	}
	return best, true
}

func main() {
	fmt.Println("Go generics and constraints")
	fmt.Printf("Sum of ints: %d\n", Sum([]int{2, 4, 6}))
	fmt.Printf("Sum of custom IDs: %d\n", Sum([]UserID{10, 20, 30}))
	fmt.Printf("Sum of prices: %.2f\n", Sum([]Price{2.5, 3.25, 4.0}))

	if value, ok := Min([]string{"pear", "apple", "orange"}); ok {
		fmt.Printf("Smallest string: %s\n", value)
	}
	if value, ok := Min([]int64{9, -2, 7}); ok {
		fmt.Printf("Smallest int64: %d\n", value)
	}

	fmt.Println("\nTry changing the type sets and calling the functions with another named type.")
}
