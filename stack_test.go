package apperr_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperr "github.com/selfshop-dev/lib-apperr"
)

func TestFormatStack_EmptyInput(t *testing.T) {
	t.Parallel()

	assert.Empty(t, apperr.FormatStack(nil))
	assert.Empty(t, apperr.FormatStack([]uintptr{}))
}

func TestFormatStack_ContainsCallSite(t *testing.T) {
	t.Parallel()

	e := buildErrorWithStack()

	if len(e.Stack()) == 0 {
		t.Skip("stack capture returned no frames")
	}

	stack := apperr.FormatStack(e.Stack())
	require.NotEmpty(t, stack)
	assert.Contains(t, stack, "stack_test.go")
}

func TestFormatStack_FiltersRuntimeFrames(t *testing.T) {
	t.Parallel()

	e := buildErrorWithStack()

	if len(e.Stack()) == 0 {
		t.Skip("stack capture returned no frames")
	}

	stack := apperr.FormatStack(e.Stack())

	for line := range strings.SplitSeq(stack, "\n") {
		assert.False(t, strings.HasPrefix(line, "runtime."),
			"FormatStack: contains runtime frame: %q", line)
		assert.False(t, strings.HasPrefix(line, "testing."),
			"FormatStack: contains testing frame: %q", line)
	}
}

func TestFormatStack_FiltersApperrFrames(t *testing.T) {
	t.Parallel()

	e := buildErrorWithStack()

	if len(e.Stack()) == 0 {
		t.Skip("stack capture returned no frames")
	}

	stack := apperr.FormatStack(e.Stack())
	assert.NotContains(t, stack, "github.com/selfshop-dev/lib-apperr.")
}

// TestWithStack_CapturedAtCallSite verifies the stack points to the function
// that called WithStack, not to internals of lib-apperr.
func TestWithStack_CapturedAtCallSite(t *testing.T) {
	t.Parallel()

	e := buildErrorWithStack()

	if len(e.Stack()) == 0 {
		t.Skip("stack capture returned no frames")
	}

	stack := apperr.FormatStack(e.Stack())
	assert.Contains(t, stack, "stack_test.go")
}

// buildErrorWithStack is a separate non-inlined function so the call site
// (stack_test.go) appears as a distinct frame in the captured stack.
//
//go:noinline
func buildErrorWithStack() *apperr.Error {
	return apperr.Internal("test error").WithStack()
}
