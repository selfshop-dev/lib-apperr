package apperr

import (
	"runtime"
	"strconv"
	"strings"
)

// maxStackDepth is the maximum number of stack frames captured by [Error.WithStack].
// 32 frames is sufficient for most service call chains; deeper stacks are truncated.
const maxStackDepth = 32

// captureStack records the current goroutine's call stack as a slice of
// program counters. skip controls how many frames above captureStack itself
// are omitted:
//
//	skip=0 → first frame is the direct caller of captureStack
//	skip=1 → first frame is the caller's caller (used by [Error.WithStack]
//				to exclude the WithStack frame itself)
func captureStack(skip int) []uintptr {
	pcs := make([]uintptr, maxStackDepth)
	n := runtime.Callers(skip+2, pcs)
	return pcs[:n]
}

// FormatStack converts captured program counters into a human-readable string.
//
//	github.com/example/payments.(*Service).Create
//	        /home/user/payments/service.go:42
func FormatStack(pcs []uintptr) string {
	if len(pcs) == 0 {
		return ""
	}
	frames := runtime.CallersFrames(pcs)
	var sb strings.Builder
	for {
		f, more := frames.Next()
		if !isRuntimeFrame(f.Function) {
			sb.WriteString(f.Function)
			sb.WriteByte('\n')
			sb.WriteByte('\t')
			sb.WriteString(f.File)
			sb.WriteByte(':')
			sb.WriteString(strconv.Itoa(f.Line))
			sb.WriteByte('\n')
		}
		if !more {
			break
		}
	}
	return sb.String()
}

// isRuntimeFrame reports whether fn is a frame that should be excluded from
// formatted stack traces. Only runtime and testing frames are filtered —
// lib-apperr frames are excluded via the skip argument passed to
// [runtime.Callers] in captureStack, not by string matching.
func isRuntimeFrame(fn string) bool {
	return strings.HasPrefix(fn, "runtime.") ||
		strings.HasPrefix(fn, "testing.")
}
