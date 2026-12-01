package nullable

// Nullable represents any type that may have no value.
type Nullable[T any] struct {
	val *T
}

// NewNull creates a new [Nullable] without value.
func NewNull[T any]() *Nullable[T] {
	return &Nullable[T]{val: nil}
}

// New creates a new [Nullable] with value 'v'.
func New[T any](v T) *Nullable[T] {
	return &Nullable[T]{val: &v}
}

// Set sets the n's value to 'v'.
func (n *Nullable[T]) Set(v T) {
	n.val = &v
}

// Null sets n as having no value.
func (n *Nullable[T]) Null() {
	n.val = nil
}

// Get returns (n's value, true) if n has a value and (T's [zero value], false) if n has no value.
//
// [zero value]: https://go.dev/ref/spec#The_zero_value
func (n *Nullable[T]) Get() (T, bool) {
	if !n.Has() {
		var zero T
		return zero, false
	}
	return *n.val, true
}

// Has reports whether n has a value.
func (n *Nullable[T]) Has() bool {
	return n.val != nil
}
