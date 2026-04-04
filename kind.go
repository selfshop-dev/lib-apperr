package apperr

// Kind is the semantic classification of a domain error.
// The response package maps Kind to an HTTP status code.
// A future grpc package would map Kind to gRPC status codes.
//
// Kind values are part of the public API — do not reorder or remove existing
// values, as that would change their iota integer representation and break
// any code that stores or transmits Kind as a number.
type Kind uint8

// Domain error kinds ordered from most to least specific.
// [KindInternal] is the zero value — a safe default that maps to HTTP 500.
const (
	KindInternal      Kind = iota // unexpected failure — HTTP 500
	KindUnknown                   // explicitly unclassified — HTTP 500
	KindNotFound                  // resource absent — HTTP 404
	KindUnauthorized              // authentication required — HTTP 401
	KindForbidden                 // insufficient permission — HTTP 403
	KindConflict                  // state conflict — HTTP 409
	KindUnprocessable             // semantic validation failure — HTTP 422
	KindUnavailable               // dependency temporarily down — HTTP 503
	KindTimeout                   // operation exceeded deadline — HTTP 504
)

// String returns the stable snake_case name of the Kind.
// The returned strings are part of the public API contract — they appear in
// logs and error messages consumed by external systems.
func (k Kind) String() string {
	switch k {
	case KindInternal:
		return "internal"
	case KindNotFound:
		return "not_found"
	case KindUnauthorized:
		return "unauthorized"
	case KindForbidden:
		return "forbidden"
	case KindConflict:
		return "conflict"
	case KindUnprocessable:
		return "unprocessable"
	case KindUnavailable:
		return "unavailable"
	case KindTimeout:
		return "timeout"
	default:
		return "unknown"
	}
}

// Retryable reports whether an operation that failed with this Kind may be
// safely retried by the caller without any state change on their side.
func (k Kind) Retryable() bool {
	return k == KindUnavailable || k == KindTimeout
}
