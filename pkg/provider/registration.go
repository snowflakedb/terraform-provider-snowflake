package provider

// MergeRegistered copies src into dest. A key that is already in dest panics.
func MergeRegistered[M ~map[string]V, V any](dest, src M) M {
	for name, value := range src {
		if _, exists := dest[name]; exists {
			panic("already registered: " + name)
		}
		dest[name] = value
	}
	return dest
}
