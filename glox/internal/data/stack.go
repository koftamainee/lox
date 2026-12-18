package data

type Stack[T any] struct {
	Items []T
}

func (s *Stack[T]) Push(value T) {
	s.Items = append(s.Items, value)
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.Items) == 0 {
		var zero T
		return zero, false
	}
	return s.Items[len(s.Items)-1], true
}

func (s *Stack[T]) Pop() (T, bool) {
	value, ok := s.Peek()
	if ok {
		last := len(s.Items) - 1
		clear(s.Items[last:])
		s.Items = s.Items[:last]
	}
	return value, ok
}

func (s *Stack[T]) Len() int {
	return len(s.Items)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.Items) == 0
}
