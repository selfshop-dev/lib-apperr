package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperr "github.com/selfshop-dev/lib-apperr"
)

func TestAs(t *testing.T) {
	t.Parallel()

	t.Run("returns *Error and true for direct *Error", func(t *testing.T) {
		t.Parallel()
		e := apperr.NotFound("user", 1)
		got, ok := apperr.As(e)
		require.True(t, ok)
		require.NotNil(t, got)
		assert.Equal(t, apperr.KindNotFound, got.Kind)
	})

	t.Run("unwraps from fmt.Errorf chain", func(t *testing.T) {
		t.Parallel()
		e := apperr.NotFound("order", 99)
		wrapped := fmt.Errorf("handler: %w", e)

		got, ok := apperr.As(wrapped)
		require.True(t, ok)
		assert.Same(t, e, got)
	})

	t.Run("returns nil and false for plain error", func(t *testing.T) {
		t.Parallel()
		got, ok := apperr.As(errors.New("plain"))
		assert.False(t, ok)
		assert.Nil(t, got)
	})

	t.Run("returns nil and false for nil", func(t *testing.T) {
		t.Parallel()
		got, ok := apperr.As(nil)
		assert.False(t, ok)
		assert.Nil(t, got)
	})
}

func TestIs(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		want bool
		err  error
	}{
		{"direct *Error", true, apperr.NotFound("x", 1)},
		{"wrapped *Error", true, fmt.Errorf("w: %w", apperr.Internal("x"))},
		{"plain error", false, errors.New("plain")},
		{"nil", false, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, apperr.Is(tc.err))
		})
	}
}

func TestKindOf(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		want apperr.Kind
		err  error
	}{
		{"not found", apperr.KindNotFound, apperr.NotFound("user", 1)},
		{"internal", apperr.KindInternal, apperr.Internal("fail")},
		{"timeout", apperr.KindTimeout, apperr.Timeout("query")},
		{"wrapped", apperr.KindForbidden, fmt.Errorf("w: %w", apperr.Forbidden("no access"))},
		{"plain error", apperr.KindUnknown, errors.New("plain")},
		{"nil", apperr.KindUnknown, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, apperr.KindOf(tc.err))
		})
	}
}

func TestIsKind(t *testing.T) {
	t.Parallel()

	e := apperr.NotFound("item", 5)

	assert.True(t, apperr.IsKind(e, apperr.KindNotFound))
	assert.False(t, apperr.IsKind(e, apperr.KindInternal))
	assert.False(t, apperr.IsKind(nil, apperr.KindNotFound))
}
