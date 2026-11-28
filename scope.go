package scope

import (
	"math/bits"
	"runtime"
	"sync"
)

var defaultKey Key[any]

// With runs fn synchronously with value bound to the default scope on the
// current goroutine. A nested With temporarily replaces that scope's value.
func With(value any, fn func()) {
	defaultKey.With(value, fn)
}

// Value returns the nearest active value bound by [With] on the current
// goroutine, or nil if there is no binding.
func Value() any {
	return defaultKey.Value()
}

// Key identifies an independent set of scoped bindings for values of type T.
// Its zero value is ready to use. Bindings belong to the address of the Key,
// so call With and Value on the same instance. A Key can be shared by multiple
// goroutines.
type Key[T any] struct {
	key valueKey
}

// Give keys a nonzero size so distinct keys always have distinct addresses.
type valueKey struct{ _ byte }

type binding struct {
	key   *valueKey
	value any
}

type extraSlot struct {
	binding
	next uint // Next free extra slot, plus one. Zero marks the end of the list.
}

var bindings = struct {
	sync.Mutex
	roots     [rootCount]binding
	freeRoots uint64
	extra     []extraSlot
	freeExtra uint // First free extra slot, plus one.
}{freeRoots: ^uint64(0) >> (64 - rootCount)}

// With calls fn synchronously with value bound to k on the current goroutine.
// A nested binding replaces the outer value for the duration of fn. The
// binding is released when fn exits, including if it panics or calls
// [runtime.Goexit].
func (k *Key[T]) With(value T, fn func()) {
	slot := bind(&k.key, value)
	defer unbind(slot)
	callRootMarker(slot, fn)
}

func bind(key *valueKey, value any) uint {
	bindings.Lock()
	defer bindings.Unlock()
	entry := binding{key: key, value: value}
	if free := bindings.freeRoots; free != 0 {
		slot := bits.TrailingZeros64(free)
		bindings.freeRoots = free & (free - 1)
		bindings.roots[slot] = entry
		return uint(slot)
	}
	extra := uint(len(bindings.extra))
	if bindings.freeExtra == 0 {
		bindings.extra = append(bindings.extra, extraSlot{binding: entry})
	} else {
		extra = bindings.freeExtra - 1
		bindings.freeExtra = bindings.extra[extra].next
		bindings.extra[extra] = extraSlot{binding: entry}
	}
	return rootCount + extra
}

func unbind(slot uint) {
	bindings.Lock()
	if slot < rootCount {
		bindings.roots[slot] = binding{}
		bindings.freeRoots |= uint64(1) << slot
	} else {
		extra := slot - rootCount
		bindings.extra[extra] = extraSlot{next: bindings.freeExtra}
		bindings.freeExtra = extra + 1
	}
	bindings.Unlock()
}

// Value returns the nearest active binding of k on the current goroutine,
// or the zero value of T if there is no binding. A bound zero value shadows
// outer bindings.
func (k *Key[T]) Value() T {
	value, _ := currentValue(&k.key).(T)
	return value
}

func currentValue(key *valueKey) any {
	var buffer [64]uintptr
	pcs := buffer[:]
	var slot uint
	for scanned := 0; ; {
		n := runtime.Callers(2, pcs)
		for _, pc := range pcs[scanned:n] {
			if pc < firstMarkerPC || pc > lastMarkerPC {
				continue
			}
			code := markerCodes[pc]
			switch {
			case code == 0:
				continue
			case code > rootCount:
				slot = slot<<digitBits | uint(code-rootCount-1)
			default:
				bound := lookup(slot<<rootBits | uint(code-1))
				if bound.key == key {
					return bound.value
				}
				slot = 0
			}
		}
		if n < len(pcs) {
			return nil
		}
		scanned = n
		pcs = make([]uintptr, 2*len(pcs))
	}
}

func lookup(slot uint) (result binding) {
	bindings.Lock()
	if slot < rootCount {
		result = bindings.roots[slot]
	} else if extra := slot - rootCount; extra < uint(len(bindings.extra)) {
		result = bindings.extra[extra].binding
	}
	bindings.Unlock()
	return result
}
