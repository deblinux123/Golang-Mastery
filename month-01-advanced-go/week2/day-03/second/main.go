package main

import "fmt"

type Container[T any] interface {
	Add(value T)
	Get() []T
}

type Box[T any] struct {
	values []T
}

func (b *Box[T]) Add(value T) {
	b.values = append(b.values, value)
}

func (b *Box[T]) Get() []T {
	return b.values
}

func main() {
	intBox := Box[int]{}
	intBox.Add(12)
	intBox.Add(22)
	fmt.Println(intBox.Get())
}
