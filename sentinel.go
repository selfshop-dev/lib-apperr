package apperr

import "errors"

// As is a typed convenience wrapper around [errors.As].
// Prefer this over the standard [errors.As] when you need the concrete *[Error]
// for kind inspection, validation detail, or metadata — without declaring
// an intermediate variable.
//
// Note: [As] returns (nil, false) for a nil error argument — it does not panic.
func As(err error) (*Error, bool) {
	return errors.AsType[*Error](err)
}

// Is reports whether err chain contains a *[Error].
func Is(err error) bool { _, ok := As(err); return ok } //nolint:errcheck // *[Error] is not an error return value; blank is intentional

// KindOf returns the Kind of the first *[Error] in the chain, or KindUnknown.
func KindOf(err error) Kind {
	if ae, ok := As(err); ok {
		return ae.Kind
	}
	return KindUnknown
}

// IsKind reports whether err is a *[Error] with the given [Kind].
func IsKind(err error, k Kind) bool { return KindOf(err) == k }
