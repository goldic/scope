// Package scope binds values for the duration of a synchronous call on the
// current goroutine.
//
// Use [With] to bind a value to the default scope while a function runs.
// [Value] reads the value from any call in that scope.
//
//	scope.With(42, func() {
//		fmt.Println(scope.Value()) // 42
//	})
//
// Use separate [Var] instances for independent typed bindings, such as a
// request context and its logger.
//
//	var requestContext scope.Var[context.Context]
//	var requestLogger scope.Var[*slog.Logger]
//
//	func withRequest(ctx context.Context, logger *slog.Logger) {
//		requestContext.With(ctx, func() {
//			requestLogger.With(logger, handleRequest)
//		})
//	}
//
//	func handleRequest() {
//		ctx := requestContext.Value()
//		if ctx.Err() == nil {
//			requestLogger.Value().InfoContext(ctx, "handling request")
//		}
//	}
//
// Call [Var.With] and [Var.Value] on the same instance. A new goroutine starts
// without bindings from its parent.
//
// Bindings are recorded using ordinary Go stack frames and read with
// [runtime.Callers]. Looking up a value walks the current goroutine's stack.
package scope
