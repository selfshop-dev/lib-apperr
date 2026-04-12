package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	validation "github.com/selfshop-dev/lib-validation"

	apperr "github.com/selfshop-dev/lib-apperr"
)

func TestError_Error_Format(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		err  *apperr.Error
		want string
	}{
		{
			name: "kind only",
			err:  &apperr.Error{Kind: apperr.KindNotFound},
			want: "not_found",
		},
		{
			name: "kind and message",
			err:  &apperr.Error{Kind: apperr.KindNotFound, Message: "user 42 not found"},
			want: "not_found: user 42 not found",
		},
		{
			name: "op, kind, message",
			err:  &apperr.Error{Kind: apperr.KindNotFound, Op: "UserService.Find", Message: "user 42 not found"},
			want: "UserService.Find: not_found: user 42 not found",
		},
		{
			name: "zero value kind",
			err:  &apperr.Error{},
			want: "internal",
		},
		{
			name: "op only",
			err:  &apperr.Error{Kind: apperr.KindInternal, Op: "Service.Op"},
			want: "Service.Op: internal",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestError_Error_WithCause(t *testing.T) {
	t.Parallel()

	cause := errors.New("connection refused")
	e := apperr.Wrap(cause, apperr.KindUnavailable, "db unreachable")

	assert.Equal(t, "unavailable: db unreachable: connection refused", e.Error())
}

func TestError_Unwrap(t *testing.T) {
	t.Parallel()

	t.Run("cause reachable via errors.Is", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("root cause")
		e := apperr.Wrap(cause, apperr.KindInternal, "something failed")

		assert.ErrorIs(t, e, cause)
	})

	t.Run("nil when no cause", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("no cause here")
		assert.NoError(t, e.Unwrap())
	})

	t.Run("errors.Is traverses chain", func(t *testing.T) {
		t.Parallel()
		sentinel := errors.New("sentinel")
		e := apperr.Wrap(sentinel, apperr.KindInternal, "wrapped")
		wrapped := fmt.Errorf("outer: %w", e)

		assert.ErrorIs(t, wrapped, sentinel)
	})
}

func TestError_WithOp(t *testing.T) {
	t.Parallel()

	e := apperr.NotFound("user", 42).WithOp("UserService.Find")
	assert.Equal(t, "UserService.Find", e.Op)
}

func TestError_WithCause(t *testing.T) {
	t.Parallel()

	cause := errors.New("db error")
	e := apperr.Internal("operation failed").WithCause(cause)

	assert.ErrorIs(t, e, cause)
}

func TestError_WithMetaPair(t *testing.T) {
	t.Parallel()

	t.Run("adds key to nil meta", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("err").WithMetaPair("user_id", int64(42))

		assert.Equal(t, map[string]any{"user_id": int64(42)}, e.Meta())
	})

	t.Run("accumulates multiple keys", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("err").
			WithMetaPair("user_id", int64(1)).
			WithMetaPair("order_id", int64(2))

		assert.Equal(t, map[string]any{
			"user_id":  int64(1),
			"order_id": int64(2),
		}, e.Meta())
	})

	t.Run("nil when WithMetaPair not called", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("err")
		assert.Nil(t, e.Meta())
	})
}

func TestError_WithValidation(t *testing.T) {
	t.Parallel()

	c := validation.NewCollector("invalid input")
	c.Add(validation.Required("email"))

	e := apperr.Unprocessable("bad request").WithValidation(c.Validation())

	got := e.Validation()
	require.NotNil(t, got)
	assert.True(t, got.HasErrors())

	fe, ok := got.First("email")
	require.True(t, ok)
	assert.Equal(t, validation.CodeRequired, fe.Code)
}

func TestError_WithValidation_EmptyCollector(t *testing.T) {
	t.Parallel()

	c := validation.NewCollector("summary") // no errors added
	e := apperr.Unprocessable("bad request").WithValidation(c.Validation())

	assert.Nil(t, e.Validation())
}

func TestError_WithStack(t *testing.T) {
	t.Parallel()

	t.Run("captures non-empty stack", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("unexpected").WithStack()
		assert.NotEmpty(t, e.Stack())
	})

	t.Run("nil when WithStack not called", func(t *testing.T) {
		t.Parallel()
		e := apperr.Internal("no stack")
		assert.Nil(t, e.Stack())
	})
}

// TestError_WithMethods_ReturnSamePointer guards the single-use mutation contract.
func TestError_WithMethods_ReturnSamePointer(t *testing.T) {
	t.Parallel()

	e := apperr.Internal("base")

	assert.Same(t, e, e.WithOp("Op"))
	assert.Same(t, e, e.WithCause(errors.New("cause")))
	assert.Same(t, e, e.WithMetaPair("k", "v"))
	assert.Same(t, e, e.WithStack())
}
