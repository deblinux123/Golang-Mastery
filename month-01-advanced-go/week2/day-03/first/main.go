package main

import "fmt"

// int | int64 | float64 | constraint
func sum[T int | int64 | float64](a T, b T) T {
	return a + b
}

// comparable
func contains[T comparable](input []T, value T) bool {
	for _, v := range input {
		if v == value {
			return true
		}
	}

	return false
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(value T) {
	s.items = append(s.items, value)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T

	if len(s.items) == 0 {
		return zero, false
	}

	lastIndex := len(s.items) - 1

	value := s.items[lastIndex]

	s.items = s.items[:lastIndex]

	return value, true
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

func main() {
	// fmt.Println(sum(10, 30))
	// fmt.Println(sum(10.4, 33.4))
	// fmt.Println(sum(int64(12), int64(14)))

	// num := []int{1, 2, 3, 4}

	// fmt.Println(contains(num, 4))

	// names := []string{"farid", "ahmad", "asma"}

	// fmt.Println(contains(names, "babak"))

	numbers := Stack[int]{}

	fmt.Println(numbers.IsEmpty())

	numbers.Push(12)
	numbers.Push(22)

	fmt.Println(numbers.IsEmpty())

	val, ok := numbers.Pop()

	fmt.Println(val, ok)
	numbers.Push(22)

	fmt.Println(numbers.Size())

}
