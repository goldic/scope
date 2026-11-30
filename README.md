# scope

`scope` makes a value available to nested Go calls on the current goroutine for the duration of a callback. Use it for request IDs, loggers, and other values that helpers can read within an execution scope.

Requires Go 1.24 or newer. [Go package reference](https://pkg.go.dev/github.com/goldic/scope)

## Install

```sh
go get github.com/goldic/scope
```

## Examples

### Package-level scope

```go
package main

import (
	"fmt"

	"github.com/goldic/scope"
)

func main() {
	scope.With(42, printValue)
}

func printValue() {
	fmt.Println(scope.Value()) // 42
}
```

### Request context and logger

Use separate `Var[T]` instances to make the request context and logger available independently to helpers called on the same goroutine.

```go
package main

import (
	"context"
	"log/slog"

	"github.com/goldic/scope"
)

var (
	requestContext scope.Var[context.Context]
	requestLogger  scope.Var[*slog.Logger]
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger := slog.Default().With("request_id", "request-42")

	requestContext.With(ctx, func() {
		requestLogger.With(logger, handleRequest)
	})
}

func handleRequest() {
	ctx := requestContext.Value()
	if ctx.Err() != nil {
		return
	}
	requestLogger.Value().InfoContext(ctx, "handling request")
}
```

## Binding behavior

`scope.With` and `scope.Value` use the default scope for values of any type. Each `Var[T]` has its own typed bindings. Its zero value is ready to use.

- `scope.With` and `Var.With` run `fn` synchronously. A nested binding for the same variable shadows the outer binding until it exits. Bindings are released after normal return, panic, or `runtime.Goexit`.
- `scope.Value` returns `nil` outside a binding. `Var[T].Value` returns the zero value of `T`. A bound zero value shadows any outer binding for that variable.
- Multiple goroutines can share a `Var` and bind it independently. A newly started goroutine has its own bindings.

## Implementation

A binding reserves a reusable slot and calls a generated marker function. Reading a scope walks return addresses with `runtime.Callers` to find its nearest slot. The 64 root slots use one marker each. The first 16 have independent atomic reservations, and a mutex protects the remaining slots. Overflow slots use more markers, and the stack buffer grows as needed.

To regenerate the marker functions, run `go generate ./...`.

## License

[MIT](LICENSE)
