# scope

`scope` makes a value available to nested Go calls on the current goroutine for the duration of a callback. Use it for request IDs, loggers, and other values that helpers can read within an execution scope.

Requires Go 1.24 or newer. [Go package reference](https://pkg.go.dev/github.com/goldic/scope)

## Install

```sh
go get github.com/goldic/scope
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/goldic/scope"
)

var requestID scope.Value

func main() {
	requestID.With("request-42", handle)
}

func handle() {
	id, _ := requestID.Get().(string)
	fmt.Println(id) // request-42
}
```

A `Value` is ready to use as declared. Use the same `Value` instance to bind and read a value.

- `With(value, fn)` runs `fn` synchronously. A nested `With` for the same `Value` shadows the outer binding until it exits. Bindings are released after normal return, panic, or `runtime.Goexit`.
- `Get()` returns the nearest binding in the current goroutine, or `nil` outside a binding. A binding set to `nil` also returns `nil` and shadows any outer binding.
- Multiple goroutines can share a `Value` and bind it independently. A newly started goroutine has its own bindings.

## Implementation

`With` reserves a reusable slot and calls a generated marker function. `Get` walks return addresses with `runtime.Callers` to find the nearest slot for that `Value`. The first 64 active bindings use one marker each. Additional slots use more markers, and the stack buffer grows as needed.

To regenerate the marker functions, run `go generate ./...`.

## License

[MIT](LICENSE)
