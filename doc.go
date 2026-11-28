// Package scope binds values for the duration of a synchronous call on the
// current goroutine.
//
// Declare a [Value] for each value you want to make available to nested calls.
// The zero value is ready to use. Call [Value.With] to bind a value while a
// function runs, and [Value.Get] to read it from any call in that scope.
//
//	var requestID scope.Value
//	requestID.With("request-42", func() {
//		fmt.Println(requestID.Get())
//	})
//
// A nested binding for the same Value takes precedence until its function
// exits. Separate goroutines can bind the same Value independently. A new
// goroutine starts without bindings from its parent.
//
// Bindings are recorded using ordinary Go stack frames and read with
// [runtime.Callers]. Looking up a value walks the current goroutine's stack.
package scope
