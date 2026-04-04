package apperr

import (
	"strings"

	validation "github.com/selfshop-dev/lib-validation"
)

// Error is a single-use domain error. Construct via builders ([NotFound],
// [Wrap], [Internal], …), decorate with With* methods in a single goroutine,
// then return or wrap.
//
// With* methods mutate the receiver and return it — they are NOT copy-on-write.
// Never share a *Error across goroutines after construction, and never call
// With* after passing the error to another goroutine or storing it in a
// shared variable.
//
// Error.Error() format: "UserService.Create: not_found: user 42 not found".
type Error struct {
	cause error             // wrapped underlying error, traversed by [errors.Is] and [errors.As]
	ve    *validation.Error // optional field-level detail from lib-validation; nil unless WithValidation was called
	meta  map[string]any    // optional structured metadata; nil unless WithMetaPair was called

	// Op identifies where the error occurred. Convention: "ServiceName.MethodName".
	// Appears as the first segment in Error(): "UserService.Find: not_found: …".
	// Set via WithOp — leave empty for errors that don't need operation context.
	Op string

	Message string    // human-readable description of the failure
	stack   []uintptr // captured program counters; nil unless WithStack was called

	// Kind is the semantic classification of the error.
	// Drives HTTP status mapping, gRPC code mapping, log level selection,
	// and retry decisions. [KindInternal] is the zero value — safe default → HTTP 500.
	Kind Kind
}

// Compile-time check: [*Error] implements the error interface.
var _ error = (*Error)(nil) //nolint:errcheck // blank identifier is intentional: compile-time interface check

// Error implements the error interface.
// Format: "[Op: ]<kind>[: message][: cause]".
func (e *Error) Error() string {
	var sb strings.Builder
	if e.Op != "" {
		sb.WriteString(e.Op)
		sb.WriteString(": ")
	}
	sb.WriteString(e.Kind.String())
	if e.Message != "" {
		sb.WriteString(": ")
		sb.WriteString(e.Message)
	}
	if e.cause != nil {
		sb.WriteString(": ")
		sb.WriteString(e.cause.Error())
	}
	return sb.String()
}

// Unwrap returns the wrapped cause so [errors.Is] and [errors.As] traverse
// the chain.
func (e *Error) Unwrap() error { return e.cause }

// Validation returns the attached [*validation.Error], or nil.
func (e *Error) Validation() *validation.Error { return e.ve }

// Meta returns the structured metadata map, or nil.
func (e *Error) Meta() map[string]any { return e.meta }

// Stack returns captured program counters, or nil if [Error.WithStack] was
// not called.
func (e *Error) Stack() []uintptr { return e.stack }

// WithOp attaches the operation name. Convention: "ServiceName.MethodName".
// Not safe for concurrent use — call only during construction.
func (e *Error) WithOp(o string) *Error {
	e.Op = o
	return e
}

// WithCause wraps an underlying error. Preserved in [errors.Is] and
// [errors.As] traversal via [Error.Unwrap].
// Not safe for concurrent use — call only during construction.
func (e *Error) WithCause(c error) *Error {
	e.cause = c
	return e
}

// WithValidation attaches field-level detail from a [*validation.Error].
// Use for [KindConflict] and [KindUnprocessable] where the response should
// name the offending field.
// Not safe for concurrent use — call only during construction.
func (e *Error) WithValidation(ve *validation.Error) *Error {
	e.ve = ve
	return e
}

// WithMetaPair attaches a single key-value pair to the structured metadata.
// Multiple calls accumulate keys in the same map.
// Not safe for concurrent use — call only during construction.
func (e *Error) WithMetaPair(key string, value any) *Error {
	if e.meta == nil {
		e.meta = make(map[string]any)
	}
	e.meta[key] = value
	return e
}

// WithStack captures the current goroutine's call stack.
// skip=1 excludes the WithStack frame itself so the trace starts at the
// call site — the line that called WithStack.
//
// Opt-in — [runtime.Callers] costs ~470 ns and allocates.
// Use only on [KindInternal] and unexpected paths, not on [KindNotFound].
// Not safe for concurrent use — call only during construction.
func (e *Error) WithStack() *Error {
	e.stack = captureStack(1)
	return e
}
