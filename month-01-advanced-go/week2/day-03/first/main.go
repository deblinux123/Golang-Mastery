package main

import "fmt"

// // int | int64 | float64 | constraint
// func sum[T int | int64 | float64](a T, b T) T {
// 	return a + b
// }

// // comparable
// func contains[T comparable](input []T, value T) bool {
// 	for _, v := range input {
// 		if v == value {
// 			return true
// 		}
// 	}

// 	return false
// }

// custom constraint
type Numbers interface {
	~int | ~int32 | ~int64 | ~float64 | ~float32
}

func Sum[T Numbers](a T, b T) T {
	return a + b
}

func Multiply[T Numbers](a T, b T) T {
	return a * b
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

func printAny[T any](value T) {
	fmt.Println(value)
}

type userAge int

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

	fmt.Println(Sum(12, 3))
	fmt.Println(Multiply(2, 4))

	fmt.Println(Multiply(10, 20))             // 200
	fmt.Println(Multiply(2.5, 4.0))           // 10
	fmt.Println(Multiply(int64(5), int64(6))) // 30

	age := userAge(33)
	fmt.Println(Sum(userAge(12), userAge(12))) // support enderly type
	fmt.Println(Multiply(age, age))

	printAny("hello")
	printAny(1211111)
	printAny(12.33)
	printAny(false)
}
