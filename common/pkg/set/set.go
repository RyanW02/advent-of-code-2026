package set

import "iter"

type Set[E comparable] struct {
	m map[E]struct{}
}

func NewSet[E comparable]() Set[E] {
	return Set[E]{
		m: make(map[E]struct{}),
	}
}

func (s Set[E]) Add(el E) {
	s.m[el] = struct{}{}
}

func (s Set[E]) Contains(el E) bool {
	_, ok := s.m[el]
	return ok
}

func (s Set[E]) Delete(el E) {
	delete(s.m, el)
}

func (s Set[E]) Len() int {
	return len(s.m)
}

func (s Set[E]) Values() []E {
	values := make([]E, 0, len(s.m))
	for k := range s.m {
		values = append(values, k)
	}

	return values
}

func (s Set[E]) Seq() iter.Seq[E] {
	return func(yield func(E) bool) {
		for el := range s.m {
			if !yield(el) {
				return
			}
		}
	}
}
