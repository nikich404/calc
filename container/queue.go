package container

type Queue[T any] struct {
	items []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		items: []T{},
	}
}
func (s *Queue[T]) Push(value T) {
	s.items = append(s.items, value)
}
func (s *Queue[T]) Dequque() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	firstValue := s.items[0]
	s.items = s.items[:1]
	return firstValue, true
}

func (s *Queue[T]) Peak() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	lastIndex := len(s.items) - 1
	topValue := s.items[lastIndex]
	return topValue, true
}
func (s *Queue[T]) Len() int {
	return len(s.items)
}

func (s *Stack[T]) IsEmpty() bool {

	if len(s.items) == 0 {
		return true
	}
	return false
}
