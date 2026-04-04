package apperr

import (
	"strings"
	"testing"
)

// TestCaptureStack_FiltersApperrFrames verifies that captureStack itself does
// not appear in the formatted output — it is excluded via the skip argument
// passed to runtime.Callers, not by string matching.
func TestCaptureStack_FiltersApperrFrames(t *testing.T) {
	t.Parallel()

	pcs := callCaptureStack()
	formatted := FormatStack(pcs)

	if strings.Contains(formatted, "apperr.captureStack") {
		t.Errorf("captureStack frame leaked into output:\n%s", formatted)
	}
}

// callCaptureStack is a named, non-inlined wrapper so that
// stack_internal_test.go always appears as a distinct frame in the output.
//
//go:noinline
func callCaptureStack() []uintptr { return captureStack(0) }

func TestCaptureStack_ContainsCallSite(t *testing.T) {
	t.Parallel()

	pcs := callCaptureStack()
	formatted := FormatStack(pcs)

	if !strings.Contains(formatted, "stack_internal_test.go") {
		t.Errorf("FormatStack: expected call site stack_internal_test.go in output:\n%s", formatted)
	}
}

func TestCaptureStack_ReturnsNonEmpty(t *testing.T) {
	t.Parallel()

	pcs := captureStack(0)
	if len(pcs) == 0 {
		t.Error("captureStack(0) returned empty slice")
	}
}
