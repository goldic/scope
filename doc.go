// Package scope binds values for the duration of a synchronous call on the
// current goroutine.
//
// Use [With] to bind a value to the default scope while a function runs.
// [Value] reads the value from any call in that scope.
//
//	scope.With("request-42", func() {
//		fmt.Println(scope.Value())
//	})
//
// Declare a [Key] with a type argument to keep a typed binding independent
// of the default scope or of other keys. [Key.With] and
// [Key.Value] work with that instance. A new goroutine starts without
// bindings from its parent.
//
// Bindings are recorded using ordinary Go stack frames and read with
// [runtime.Callers]. Looking up a value walks the current goroutine's stack.
package scope
