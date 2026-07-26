package container

type Stack[T any] struct {
	items []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		items: []T{},
	}
}
func (s *Stack[T]) Push(value T) {
	s.items = append(s.items, value)
}
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	lastIndex := len(s.items) - 1
	topValue := s.items[lastIndex]

	s.items = s.items[:lastIndex]

	return topValue, true
}

func (s *Stack[T]) Peak() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	lastIndex := len(s.items) - 1
	topValue := s.items[lastIndex]
	return topValue, true
}
func (s *Stack[T]) Len() int {
	return len(s.items)
}

func (s *Stack[T]) IsEmpty() bool {

	if len(s.items) == 0 {
		return true
	}
	return false
}
