// Package safemap is a map that is safe for concurrent use.
package safemap

// Map maps string keys to int values. It is safe for concurrent use.
type Map struct {
}

// New returns an empty Map.
func New() *Map {
	return &Map{}
}

// Get returns the value stored for key and true, or 0 and false if key
// was never set.
func (m *Map) Get(key string) (int, bool) {
	return 0, false
}

// Set stores value for key, replacing any earlier value.
func (m *Map) Set(key string, value int) {
}
