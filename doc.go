// Package apperr provides domain-level error classification for Go services.
//
// It is transport-agnostic: apperr carries no HTTP, gRPC, or logging
// dependencies. Transport mapping lives in the consuming layer — lib-response
// for HTTP status codes, zapx for structured log fields.
//
// # Motivation
//
// Standard Go errors carry no semantic classification. A "user not found"
// error and a "database down" error are both just error — the HTTP handler
// has no principled way to distinguish a 404 from a 503 without parsing
// message strings or defining its own type hierarchy.
//
// apperr solves this with [Kind]: a stable, transport-agnostic classification
// that drives HTTP status mapping, gRPC code mapping, log level selection,
// and retry decisions — all without coupling domain code to any transport.
//
// # Construction
//
// Use typed builder functions instead of constructing [Error] directly:
//
//	// Leaf error — no underlying cause
//	return apperr.NotFound("user", id)
//
//	// Wrapping a low-level error
//	return apperr.Wrap(err, apperr.KindUnavailable, "postgres unreachable")
//
//	// With operation name for structured logging
//	return apperr.NotFound("order", id).WithOp("OrderService.Find")
//
//	// Internal error with stack trace on unexpected paths
//	return apperr.Internal("invariant violated").
//	    WithOp("PaymentService.Charge").
//	    WithStack()
//
// # Inspection
//
// Use [As], [Is], [KindOf], and [IsKind] to inspect the error chain:
//
//	// In HTTP middleware — map to status code
//	if ae := apperr.As(err); ae != nil {
//	    status := kindToStatus(ae.Kind)
//	    // ...
//	}
//
//	// Quick kind check without unwrapping
//	if apperr.IsKind(err, apperr.KindNotFound) {
//	    return cached
//	}
//
//	// Retry decision
//	if apperr.KindOf(err).Retryable() {
//	    return retry(ctx, op)
//	}
//
// # Validation integration
//
// Use [Error.WithValidation] to attach field-level detail from lib-validation
// when the response layer needs to surface which field caused the error:
//
//	c := validation.NewCollector("conflict on email")
//	c.Add(validation.Conflict("email", "already registered"))
//	return apperr.Conflict("email taken").WithValidation(c.Validation())
//
// Or use the convenience builder:
//
//	return apperr.ConflictField("email", "already registered")
//
// # Concurrency
//
// [Error] is single-use. Construct and decorate within a single goroutine,
// then return or wrap. [Error.WithOp], [Error.WithCause], [Error.WithMetaPair],
// and [Error.WithStack] mutate the receiver — they are NOT copy-on-write.
// Never call With* after passing an error to another goroutine or storing it
// in a shared variable.
//
// # Stack traces
//
// Stack capture is opt-in via [Error.WithStack] because [runtime.Callers]
// costs ~470 ns and allocates. Capture only on unexpected paths — never on
// routine not-found or validation errors:
//
//	// Good: internal unexpected failure
//	return apperr.Internal("unexpected nil pointer").WithStack()
//
//	// Bad: routine not-found — stack adds cost with no benefit
//	return apperr.NotFound("user", id).WithStack()
//
// # Performance
//
// Hot-path operations allocate nothing:
//   - [As], [KindOf]: ~5 ns, 0 allocs
//   - [Wrap] with static message: ~4 ns, 0 allocs (compiler inlines, no heap escape)
//
// Builder functions with fmt.Sprintf ([NotFound], [Internalf], etc.):
//   - ~143 ns, 1 alloc — the alloc is the formatted message string
//
// Prefer [Wrap] over format builders on hot paths when the message is static.
package apperr
