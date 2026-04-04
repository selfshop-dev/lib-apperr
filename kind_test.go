package apperr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	apperr "github.com/selfshop-dev/lib-apperr"
)

func TestKind_String(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		want string
		kind apperr.Kind
	}{
		{"internal", apperr.KindInternal},
		{"unknown", apperr.KindUnknown},
		{"not_found", apperr.KindNotFound},
		{"unauthorized", apperr.KindUnauthorized},
		{"forbidden", apperr.KindForbidden},
		{"conflict", apperr.KindConflict},
		{"unprocessable", apperr.KindUnprocessable},
		{"unavailable", apperr.KindUnavailable},
		{"timeout", apperr.KindTimeout},
		{"internal", apperr.Kind(0)},
		{"unknown", apperr.Kind(255)},
	}

	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.kind.String())
		})
	}
}

// TestKind_String_Contract guards the public API — string values must never
// change because external systems (logs, clients) depend on them.
func TestKind_String_Contract(t *testing.T) {
	t.Parallel()

	contract := map[apperr.Kind]string{
		apperr.KindInternal:      "internal",
		apperr.KindUnknown:       "unknown",
		apperr.KindNotFound:      "not_found",
		apperr.KindUnauthorized:  "unauthorized",
		apperr.KindForbidden:     "forbidden",
		apperr.KindConflict:      "conflict",
		apperr.KindUnprocessable: "unprocessable",
		apperr.KindUnavailable:   "unavailable",
		apperr.KindTimeout:       "timeout",
	}

	for kind, want := range contract {
		assert.Equal(t, want, kind.String(), "Kind(%d).String() — breaking API change", kind)
	}
}

func TestKind_Retryable(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		want bool
		kind apperr.Kind
	}{
		{true, apperr.KindUnavailable},
		{true, apperr.KindTimeout},
		{false, apperr.KindInternal},
		{false, apperr.KindUnknown},
		{false, apperr.KindNotFound},
		{false, apperr.KindUnauthorized},
		{false, apperr.KindForbidden},
		{false, apperr.KindConflict},
		{false, apperr.KindUnprocessable},
	}

	for _, tc := range tests {
		t.Run(tc.kind.String(), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.kind.Retryable())
		})
	}
}

// TestKind_ZeroValue guards that the zero value is KindInternal — safe default → 500.
func TestKind_ZeroValue(t *testing.T) {
	t.Parallel()

	var k apperr.Kind
	assert.Equal(t, apperr.KindInternal, k)
}
