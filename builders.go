package apperr

import (
	"fmt"

	validation "github.com/selfshop-dev/lib-validation"
)

func newError(k Kind, msg string) *Error {
	return &Error{Kind: k, Message: msg}
}

func newErrorf(k Kind, format string, args ...any) *Error {
	return &Error{Kind: k, Message: fmt.Sprintf(format, args...)}
}

// Wrap converts a plain error into a [*Error] preserving the original as
// cause. The cause is accessible via [errors.Is] and [errors.As].
//
//	if errors.Is(err, sql.ErrNoRows) {
//	    return apperr.Wrap(err, apperr.KindNotFound, "user not found")
//	}
//
// Wrap converts a plain error into a [*Error] preserving the original as cause.
func Wrap(cause error, k Kind, message string) *Error {
	return &Error{Kind: k, Message: message, cause: cause}
}

// Wrapf is [Wrap] with a formatted message.
func Wrapf(cause error, k Kind, format string, args ...any) *Error {
	return &Error{Kind: k, Message: fmt.Sprintf(format, args...), cause: cause}
}

// WrapOp is [Wrap] with an operation name set in one call.
func WrapOp(cause error, k Kind, op, message string) *Error {
	return &Error{Kind: k, Message: message, Op: op, cause: cause}
}

// NotFound returns a [KindNotFound] error for a missing resource.
//
//	return apperr.NotFound("user", id)
//	// Error(): "not_found: user 42 not found"
func NotFound(resource string, id any) *Error {
	return newErrorf(KindNotFound, "%s %v not found", resource, id)
}

// NotFoundf returns a [KindNotFound] error with a formatted message.
func NotFoundf(msg string, args ...any) *Error { return newErrorf(KindNotFound, msg, args...) }

// Unauthorized returns a [KindUnauthorized] error.
func Unauthorized(reason string) *Error { return newError(KindUnauthorized, reason) }

// Unauthorizedf returns a [KindUnauthorized] error with a formatted message.
func Unauthorizedf(msg string, args ...any) *Error {
	return newErrorf(KindUnauthorized, msg, args...)
}

// Forbidden returns a [KindForbidden] error.
func Forbidden(reason string) *Error { return newError(KindForbidden, reason) }

// Forbiddenf returns a [KindForbidden] error with a formatted message.
func Forbiddenf(msg string, args ...any) *Error { return newErrorf(KindForbidden, msg, args...) }

// Conflict returns a [KindConflict] error.
func Conflict(reason string) *Error { return newError(KindConflict, reason) }

// Conflictf returns a [KindConflict] error with a formatted message.
func Conflictf(msg string, args ...any) *Error { return newErrorf(KindConflict, msg, args...) }

// ConflictField returns a [KindConflict] error with a single-field
// [*validation.Error] attached, so the response layer can surface which
// field caused the conflict.
//
//	return apperr.ConflictField("email", "already registered")
//	// response body: {"extensions":{"fields":[{"field":"email","code":"conflict",...}]}}
func ConflictField(field, reason string) *Error {
	c := validation.NewCollector("conflict on " + field)
	c.Add(validation.Conflict(field, reason))
	return newError(KindConflict, reason).WithValidation(c.Validation())
}

// Unprocessable returns a [KindUnprocessable] error.
func Unprocessable(reason string) *Error { return newError(KindUnprocessable, reason) }

// Unprocessablef returns a [KindUnprocessable] error with a formatted message.
func Unprocessablef(msg string, args ...any) *Error {
	return newErrorf(KindUnprocessable, msg, args...)
}

// Unavailable returns a [KindUnavailable] error for a temporarily degraded
// dependency.
//
//	return apperr.Unavailable("postgres")
//	// Error(): "unavailable: postgres is temporarily unavailable"
func Unavailable(dep string) *Error {
	return newErrorf(KindUnavailable, "%s is temporarily unavailable", dep)
}

// Unavailablef returns a [KindUnavailable] error with a formatted message.
func Unavailablef(msg string, args ...any) *Error {
	return newErrorf(KindUnavailable, msg, args...)
}

// Timeout returns a [KindTimeout] error for an operation that exceeded its
// deadline.
//
//	return apperr.Timeout("db.Query")
//	// Error(): "timeout: db.Query timed out"
func Timeout(op string) *Error { return newErrorf(KindTimeout, "%s timed out", op) }

// Timeoutf returns a [KindTimeout] error with a formatted message.
func Timeoutf(msg string, args ...any) *Error { return newErrorf(KindTimeout, msg, args...) }

// Internal returns a [KindInternal] error for unexpected failures.
// Consider attaching a stack trace on truly unexpected paths:
//
//	return apperr.Internal("invariant violated").WithStack()
func Internal(msg string) *Error { return newError(KindInternal, msg) }

// Internalf returns a [KindInternal] error with a formatted message.
func Internalf(msg string, args ...any) *Error { return newErrorf(KindInternal, msg, args...) }
