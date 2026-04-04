package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperr "github.com/selfshop-dev/lib-apperr"
	validation "github.com/selfshop-dev/lib-validation"
)

func TestNotFound(t *testing.T) {
	t.Parallel()

	e := apperr.NotFound("user", int64(42))
	assert.Equal(t, apperr.KindNotFound, e.Kind)
	assert.Equal(t, "user 42 not found", e.Message)
}

func TestNotFoundf(t *testing.T) {
	t.Parallel()

	e := apperr.NotFoundf("item %d in list %d not found", 5, 99)
	assert.Equal(t, apperr.KindNotFound, e.Kind)
	assert.Equal(t, "item 5 in list 99 not found", e.Message)
}

func TestWrap(t *testing.T) {
	t.Parallel()

	cause := errors.New("connection timeout")
	e := apperr.Wrap(cause, apperr.KindUnavailable, "db unavailable")

	assert.Equal(t, apperr.KindUnavailable, e.Kind)
	assert.Equal(t, "db unavailable", e.Message)
	assert.ErrorIs(t, e, cause)
}

func TestWrapf(t *testing.T) {
	t.Parallel()

	cause := errors.New("i/o error")
	e := apperr.Wrapf(cause, apperr.KindInternal, "process order %d", 42)

	assert.Equal(t, apperr.KindInternal, e.Kind)
	assert.Equal(t, "process order 42", e.Message)
	assert.ErrorIs(t, e, cause)
}

func TestWrapOp(t *testing.T) {
	t.Parallel()

	cause := errors.New("sql: no rows")
	e := apperr.WrapOp(cause, apperr.KindNotFound, "UserRepo.FindByID", "user not found")

	assert.Equal(t, "UserRepo.FindByID", e.Op)
	assert.Equal(t, apperr.KindNotFound, e.Kind)
	assert.ErrorIs(t, e, cause)
}

// TestBuilders_KindAndMessage verifies every builder sets correct Kind and
// non-empty Message. A missing case here means a new builder was added without
// a test.
func TestBuilders_KindAndMessage(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		kind apperr.Kind
		err  *apperr.Error
	}{
		{"Unauthorized", apperr.KindUnauthorized, apperr.Unauthorized("bad token")},
		{"Unauthorizedf", apperr.KindUnauthorized, apperr.Unauthorizedf("token %s expired", "abc")},
		{"Forbidden", apperr.KindForbidden, apperr.Forbidden("no access")},
		{"Forbiddenf", apperr.KindForbidden, apperr.Forbiddenf("role %s required", "admin")},
		{"Conflict", apperr.KindConflict, apperr.Conflict("email taken")},
		{"Conflictf", apperr.KindConflict, apperr.Conflictf("slug %q taken", "test")},
		{"Unprocessable", apperr.KindUnprocessable, apperr.Unprocessable("bad data")},
		{"Unprocessablef", apperr.KindUnprocessable, apperr.Unprocessablef("field %s invalid", "x")},
		{"Unavailable", apperr.KindUnavailable, apperr.Unavailable("postgres")},
		{"Unavailablef", apperr.KindUnavailable, apperr.Unavailablef("%s down", "redis")},
		{"Timeout", apperr.KindTimeout, apperr.Timeout("query")},
		{"Timeoutf", apperr.KindTimeout, apperr.Timeoutf("%s timed out", "rpc")},
		{"Internal", apperr.KindInternal, apperr.Internal("unexpected")},
		{"Internalf", apperr.KindInternal, apperr.Internalf("panic in %s", "worker")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.kind, tc.err.Kind)
			assert.NotEmpty(t, tc.err.Message)
		})
	}
}

func TestConflictField(t *testing.T) {
	t.Parallel()

	e := apperr.ConflictField("email", "already registered")

	assert.Equal(t, apperr.KindConflict, e.Kind)
	assert.Equal(t, "already registered", e.Message)

	ve := e.Validation()
	require.NotNil(t, ve)
	assert.True(t, ve.HasErrors())

	fe, ok := ve.First("email")
	require.True(t, ok)
	assert.Equal(t, validation.CodeConflict, fe.Code)
	assert.Equal(t, "already registered", fe.Message)
}

// TestConflictField_ChainPreservesValidation guards that wrapping a ConflictField
// error with fmt.Errorf does not lose the attached *validation.Error.
func TestConflictField_ChainPreservesValidation(t *testing.T) {
	t.Parallel()

	e := apperr.ConflictField("slug", "already taken")
	wrapped := fmt.Errorf("service: %w", e)

	ae, ok := apperr.As(wrapped)
	require.True(t, ok)
	assert.NotNil(t, ae.Validation())
}
