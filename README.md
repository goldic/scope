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

func main() {
	scope.With("request-42", handle)
}

func handle() {
	id, _ := scope.Value().(string)
	fmt.Println(id) // request-42
}
```

`scope.With` and `scope.Value` use the default scope for values of any type. Use `Key[T]` for an independent, typed binding. Its zero value is ready to use.

```go
var requestID scope.Key[string]

requestID.With("request-42", func() {
	fmt.Println(requestID.Value()) // request-42
})
```

- `scope.With` and `Key.With` run `fn` synchronously. A nested binding for the same key shadows the outer binding until it exits. Bindings are released after normal return, panic, or `runtime.Goexit`.
- `scope.Value` returns `nil` outside a binding. `Key[T].Value` returns the zero value of `T`. A bound zero value shadows any outer binding for that key.
- Multiple goroutines can share a `Key` and bind it independently. A newly started goroutine has its own bindings.

## Implementation

A binding reserves a reusable slot and calls a generated marker function. Reading a scope walks return addresses with `runtime.Callers` to find its nearest slot. The first 64 active bindings use one marker each. Additional slots use more markers, and the stack buffer grows as needed.

To regenerate the marker functions, run `go generate ./...`.

## License

[MIT](LICENSE)
