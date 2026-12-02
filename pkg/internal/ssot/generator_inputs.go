package ssot

import "fmt"

// AdaptOutputs adapts every SHOW and DESCRIBE output that a generator emits, in the order of objects, SHOW before DESCRIBE.
// emits is the generator's switch and filter for one output of one object.
func AdaptOutputs[T any](objects []Object, emits func(Object, OutputKind) bool, adapt func(Object, OutputKind) T) []T {
	var out []T
	for _, obj := range objects {
		for _, kind := range OutputKinds {
			if emits(obj, kind) {
				out = append(out, adapt(obj, kind))
			}
		}
	}
	return out
}

// MergeByName appends the adapted entries to the legacy ones. A legacy entry with an adapted name panics: an object
// moved to ssot is removed from the legacy definitions. An adapted name that repeats panics too. The legacy entries may
// repeat a name among themselves. label names the generator in the message.
func MergeByName[T any](legacy, adapted []T, name func(T) string, label string) []T {
	requireUniqueNames(adapted, name, label)
	adaptedNames := make(map[string]struct{}, len(adapted))
	for _, entry := range adapted {
		adaptedNames[name(entry)] = struct{}{}
	}
	for _, entry := range legacy {
		if _, dup := adaptedNames[name(entry)]; dup {
			panic(fmt.Sprintf("%s object %q is defined in ssot and in the legacy definitions; remove the legacy one", label, name(entry)))
		}
	}
	return append(append(make([]T, 0, len(legacy)+len(adapted)), legacy...), adapted...)
}

// MergeSharedByName puts the adapted entries in place of the legacy entries of the same name: the legacy entries without
// an adapted one keep their order, and the adapted entries follow. Use it only for legacy definitions that another
// generator reads too, where an object moved to ssot for this generator stays in the list for the other one. Otherwise,
// use MergeByName. An adapted name that repeats panics. label names the generator in the message.
func MergeSharedByName[T any](legacy, adapted []T, name func(T) string, label string) []T {
	requireUniqueNames(adapted, name, label)
	replaced := make(map[string]struct{}, len(adapted))
	for _, entry := range adapted {
		replaced[name(entry)] = struct{}{}
	}
	merged := make([]T, 0, len(legacy)+len(adapted))
	for _, entry := range legacy {
		if _, ok := replaced[name(entry)]; !ok {
			merged = append(merged, entry)
		}
	}
	return append(merged, adapted...)
}

// requireUniqueNames panics when two entries share a name. label names the generator in the message.
func requireUniqueNames[T any](entries []T, name func(T) string, label string) {
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if _, dup := seen[name(entry)]; dup {
			panic(fmt.Sprintf("duplicate %s object name %q", label, name(entry)))
		}
		seen[name(entry)] = struct{}{}
	}
}
