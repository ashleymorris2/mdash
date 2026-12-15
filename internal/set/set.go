package set

// Set is a collection of unique values.
//
// The element type T must be comparable.
type Set[T comparable] struct {
	m map[T]struct{}
}

// New creates a Set containing the provided values.
//
// Duplicate values are ignored.
func New[T comparable](values ...T) Set[T] {
	s := Set[T]{m: make(map[T]struct{}, len(values))}
	for _, v := range values {
		s.m[v] = struct{}{}
	}
	return s
}

// Has reports whether v is present in the set.
func (s Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}
