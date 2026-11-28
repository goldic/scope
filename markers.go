package scope

import (
	"reflect"
	"runtime"
)

//go:generate go run generate.go

const (
	rootMask  = rootCount - 1
	digitMask = digitCount - 1
)

type marker func(rest uint, fn func())

var (
	markerCodes   map[uintptr]uint8
	firstMarkerPC = ^uintptr(0)
	lastMarkerPC  uintptr
)

// Each binding starts with a root marker carrying the low bits of its slot.
// Larger slots use digit markers for the remaining bits. The stack is read
// from the innermost frame, so the root also terminates the encoded slot.
func initMarkerCodes(roots, digits []marker) {
	markerCodes = make(map[uintptr]uint8, 2*(rootCount+digitCount))
	registerMarkerCodes(roots, 1)
	registerMarkerCodes(digits, rootCount+1)
}

func registerMarkerCodes(markers []marker, firstCode uint8) {
	for i, mark := range markers {
		code := firstCode + uint8(i)
		// Each marker can return from either fn or another marker.
		for rest := range uint(2) {
			pc := markerReturnPC(mark, rest)
			if existing := markerCodes[pc]; existing != 0 && existing != code {
				panic("scope: marker return addresses are not distinct")
			}
			markerCodes[pc] = code
			firstMarkerPC = min(firstMarkerPC, pc)
			lastMarkerPC = max(lastMarkerPC, pc)
		}
	}
}

func markerReturnPC(mark marker, rest uint) uintptr {
	entry := reflect.ValueOf(mark).Pointer()
	var result uintptr
	mark(rest, func() {
		var pcs [32]uintptr
		n := runtime.Callers(1, pcs[:])
		for _, pc := range pcs[:n] {
			// Marker functions are never inlined. Keep the outermost match
			// when calibrating a marker that calls itself.
			if fn := runtime.FuncForPC(pc - 1); fn != nil && fn.Entry() == entry {
				result = pc
			}
		}
	})
	if result == 0 {
		panic("scope: marker return address unavailable")
	}
	return result
}
